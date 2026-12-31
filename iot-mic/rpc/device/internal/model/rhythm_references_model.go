package model

import "context"

// ValidateRhythmReferences 在同一快照核验每个型号的上级产品以及全局能力，空清单不加限制。
func (c Catalog) ValidateRhythmReferences(ctx context.Context, models []int64, caps []string) (bool, error) {
	var valid bool
	err := c.DB.QueryRowContext(ctx, `SELECT NOT EXISTS (
 SELECT FROM unnest($1::bigint[]) item(id) WHERE NOT EXISTS(
 SELECT FROM device.device_model m JOIN device.device_product p ON p.id=m.product_id
 WHERE m.id=item.id AND m.enabled AND p.enabled))
 AND NOT EXISTS (SELECT FROM unnest($2::text[]) item(code) WHERE NOT EXISTS(
 SELECT FROM device.device_capability c WHERE c.code=item.code AND c.enabled))`, models, caps).Scan(&valid)
	return valid, err
}
