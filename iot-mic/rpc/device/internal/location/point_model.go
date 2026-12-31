package location

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
)

// savePoint 保存实测原值。只允许时间更新的定位点触发人工复核，不把距离直接当作迁移结论。
func savePoint(ctx context.Context, tx *sql.Tx, taskID, deviceID int64, f *Fix) error {
	var previous int64
	var x, y, accuracy float64
	var system string
	var located time.Time
	err := tx.QueryRowContext(ctx, `SELECT id,longitude,latitude,coordinate_system,accuracy_m,located_at
 FROM device.location_fix WHERE device_id=$1 ORDER BY located_at DESC,id LIMIT 1`, deviceID).Scan(&previous, &x, &y, &system, &accuracy, &located)
	hasPrevious := err == nil
	if !hasPrevious && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	id := idgen.Device()
	at := time.Unix(f.LocatedAt, 0)
	_, err = tx.ExecContext(ctx, `INSERT INTO device.location_fix(id,device_id,task_id,longitude,latitude,coordinate_system,accuracy_m,located_at,province,city,district,address)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,NULLIF($9,''),NULLIF($10,''),NULLIF($11,''),NULLIF($12,''))`, id, deviceID, taskID, *f.Longitude, *f.Latitude, f.CoordinateSystem, *f.AccuracyM, at,
		strings.TrimSpace(f.Province), strings.TrimSpace(f.City), strings.TrimSpace(f.District), strings.TrimSpace(f.Address))
	if err != nil || !hasPrevious || !at.After(located) {
		return err
	}
	a, b := standardize(x, y, system)
	c, d := standardize(*f.Longitude, *f.Latitude, f.CoordinateSystem)
	distance := math.Round(meters(a, b, c, d)*100) / 100
	if distance <= accuracy+*f.AccuracyM {
		return nil
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO device.location_review(id,device_id,previous_id,current_id,distance_m) VALUES($1,$2,$3,$4,$5)`,
		idgen.Device(), deviceID, previous, id, distance)
	return err
}

// meters 使用半正矢计算球面距离，按米返回并限制浮点舍入误差。
func meters(x1, y1, x2, y2 float64) float64 {
	const rad = math.Pi / 180
	dy, dx := math.Sin((y2-y1)*rad/2), math.Sin((x2-x1)*rad/2)
	a := dy*dy + math.Cos(y1*rad)*math.Cos(y2*rad)*dx*dx
	return 2 * 6371008.8 * math.Asin(math.Sqrt(min(1, max(0, a))))
}

// standardize 仅在复核距离计算时将 BD09 和 GCJ02 近似换算至 WGS84，原始坐标不改写。
func standardize(x, y float64, system string) (float64, float64) {
	if system == "WGS84" {
		return x, y
	}
	if system == "BD09" {
		const factor = math.Pi * 3000 / 180
		x, y = x-0.0065, y-0.006
		r := math.Hypot(x, y) - 0.00002*math.Sin(y*factor)
		angle := math.Atan2(y, x) - 0.000003*math.Cos(x*factor)
		x, y = r*math.Cos(angle), r*math.Sin(angle)
	}
	if x < 72.004 || x > 137.8347 || y < 0.8293 || y > 55.8271 {
		return x, y
	}
	lon, lat := x, y
	for range 5 {
		dx, dy := gcjOffset(lon, lat)
		lon, lat = x-dx, y-dy
	}
	return lon, lat
}

// gcjOffset 计算 GCJ02 常用近似偏移量，仅用于人工复核参考。
func gcjOffset(lon, lat float64) (float64, float64) {
	const a = 6378245.0
	const e = 0.00669342162296594323
	const pi = math.Pi
	x, y := lon-105, lat-35
	wave := (20*math.Sin(6*x*pi) + 20*math.Sin(2*x*pi)) * 2 / 3
	dy := -100 + 2*x + 3*y + 0.2*y*y + 0.1*x*y + 0.2*math.Sqrt(math.Abs(x)) + wave
	dy += (20*math.Sin(y*pi) + 40*math.Sin(y*pi/3) + 160*math.Sin(y*pi/12) + 320*math.Sin(y*pi/30)) * 2 / 3
	dx := 300 + x + 2*y + 0.1*x*x + 0.1*x*y + 0.1*math.Sqrt(math.Abs(x)) + wave
	dx += (20*math.Sin(x*pi) + 40*math.Sin(x*pi/3) + 150*math.Sin(x*pi/12) + 300*math.Sin(x*pi/30)) * 2 / 3
	rad := lat * pi / 180
	m := 1 - e*math.Pow(math.Sin(rad), 2)
	return dx * 180 * math.Sqrt(m) / (a * math.Cos(rad) * pi), dy * 180 * m * math.Sqrt(m) / (a * (1 - e) * pi)
}
