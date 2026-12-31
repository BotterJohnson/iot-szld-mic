// Update 按雪花主键更新普通字段，保留创建时间并刷新修改时间。
func (m *default{{.upperStartCamelObject}}Model) Update(ctx context.Context, data *{{.upperStartCamelObject}}) error {
    query := fmt.Sprintf("update %s set %s{{if hasField "updated_at"}}, updated_at = CURRENT_TIMESTAMP{{end}} where id = $1", m.table, {{.lowerStartCamelObject}}RowsWithPlaceHolder)
    _, err := m.conn.ExecCtx(ctx, query, {{.expressionValues}})
    return err
}
