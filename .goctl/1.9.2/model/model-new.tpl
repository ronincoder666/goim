func new{{.upperStartCamelObject}}Model(conn *gorm.DB, connS sqlx.SqlConn{{if .withCache}}, c cache.CacheConf, opts ...cache.Option{{end}}) *default{{.upperStartCamelObject}}Model {
	return &default{{.upperStartCamelObject}}Model{
		DB: conn,
		{{if .withCache}}CachedConn: sqlc.NewConn(connS, c, opts...){{else}}conn:connS{{end}},
		table:      {{.table}},
	}
}

