// Insert 返回的是受影响行数，如需获取自增id，请通过data参数获取
func (m *default{{.upperStartCamelObject}}Model) Insert(ctx context.Context, data *{{.upperStartCamelObject}}) (int64, error) {
    logx.WithContext(ctx).Infof("insert data:%+v", data)
    if data == nil {
         logx.WithContext(ctx).Errorf("insert error:%+v", "param invalid")
         return 0, InputParamInvalid
    }
    result := m.DB.Debug().WithContext(ctx).Create(data)
    if result.Error != nil {
         logx.WithContext(ctx).Errorf("insert error:%+v", result.Error)
         return 0, WriteDataFailed
    }
    {{if .withCache}}
    // 删除相关缓存
    {{.keys}}
    err := m.DelCacheCtx(ctx, {{.keyValues}})
    if err != nil {
        logx.WithContext(ctx).Errorf("insert delete cache error:%+v", err)
    }
    {{end}}
    return result.RowsAffected, nil
}