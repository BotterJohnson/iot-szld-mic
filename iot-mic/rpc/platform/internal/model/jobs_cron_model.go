package model

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

var (
	errJobTime    = errors.New("任务时间规则或时区无效")
	jobExpression = regexp.MustCompile("^[0-9*/,-]+( [0-9*/,-]+){4}$")
	jobTimezone   = regexp.MustCompile("^[A-Za-z][A-Za-z0-9_+/-]*$")
)

// cronField 保存一个时间字段允许的值，额外区分日期、星期的通配写法。
type cronField struct {
	values   [60]bool
	wildcard bool
}

// parseCronField 解析数字、逗号列表、闭区间和正步长，拒绝空项及越界值。
func parseCronField(s string, lo, hi int) (cronField, error) {
	var out cronField
	for _, part := range strings.Split(s, ",") {
		field, stride, stepped := strings.Cut(part, "/")
		step := 1
		var err error
		if stepped {
			step, err = strconv.Atoi(stride)
			if err != nil || step < 1 || step > hi-lo+1 {
				return out, errJobTime
			}
		}
		start, end := lo, hi
		if field == "*" {
			out.wildcard = out.wildcard || step == 1
		} else {
			left, right, ranged := strings.Cut(field, "-")
			start, err = strconv.Atoi(left)
			if err != nil || start < lo || start > hi {
				return out, errJobTime
			}
			if ranged {
				end, err = strconv.Atoi(right)
				if err != nil || end < start || end > hi {
					return out, errJobTime
				}
			} else if !stepped {
				end = start
			}
		}
		for n := start; n <= end; n += step {
			out.values[n] = true
		}
	}
	return out, nil
}

// NextJobTime 严格从下一分钟开始。日与星期同时受限时任一满足即可，0 和 7 均表示周日。
func NextJobTime(expr, zone string, after time.Time) (time.Time, error) {
	if len(expr) > 128 || len(zone) > 64 || !jobExpression.MatchString(expr) || !jobTimezone.MatchString(zone) || zone == "Local" {
		return time.Time{}, errJobTime
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, errJobTime
	}
	parts := strings.Split(expr, " ")
	var fields [5]cronField
	for i, limits := range [5][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}} {
		fields[i], err = parseCronField(parts[i], limits[0], limits[1])
		if err != nil {
			return time.Time{}, err
		}
	}
	if fields[4].values[7] {
		fields[4].values[0] = true
	}
	at := after.Truncate(time.Minute).Add(time.Minute).In(loc)
	// 跨越没有闰日的整世纪也可命中下一个闰年；不可能的日期在固定范围内拒绝。
	bound := at.AddDate(8, 0, 1)
	for at.Before(bound) {
		y, m, d := at.Date()
		dom, dow := fields[2].values[d], fields[4].values[at.Weekday()]
		dateMatch := dom || dow
		if fields[2].wildcard || fields[4].wildcard {
			dateMatch = dom && dow
		}
		if !fields[3].values[m] || !dateMatch {
			next := time.Date(y, m, d+1, 0, 0, 0, 0, loc)
			// 个别时区在午夜切换，按绝对分钟推进以避免停留在同一天。
			if next.After(at) {
				at = next
				continue
			}
		} else if fields[1].values[at.Hour()] && fields[0].values[at.Minute()] {
			return at, nil
		}
		at = at.Add(time.Minute)
	}
	return time.Time{}, errJobTime
}
