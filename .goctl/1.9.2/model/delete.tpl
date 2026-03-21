// Delete 通过主键id删除数据，返回受影响行数
func (m *default{{.upperStartCamelObject}}Model) Delete(ctx context.Context, {{.lowerStartCamelPrimaryKey}} {{.dataType}}) (int64, error) {
    logx.WithContext(ctx).Infof("delete data:%+v", {{.lowerStartCamelPrimaryKey}})

    if {{.lowerStartCamelPrimaryKey}} <= 0 {
        logx.WithContext(ctx).Errorf("delete error:%+v", "param invalid")
        return 0, InputParamInvalid
    }

    {{if .withCache}}{{if .containsIndexCache}}
    // 先查询数据，用于生成缓存键
    data, err := m.FindOne(ctx, {{.lowerStartCamelPrimaryKey}})
    if err != nil && err != ErrNotFound {
        return 0, err
    }
    {{end}}{{end}}

    result := m.DB.Debug().WithContext(ctx).Where("{{.originalPrimaryKey}} = ?", {{.lowerStartCamelPrimaryKey}}).Delete(&{{.upperStartCamelObject}}{})
    if result.Error != nil {
      logx.WithContext(ctx).Errorf("delete error:%+v", result.Error)
      return 0, WriteDataFailed
    }

    {{if .withCache}}
    // 删除相关缓存
    {{.keys}}
	if err := m.DelCacheCtx(ctx, userTestIdKey, userTestNameKey, userTestPhoneKey); err != nil {
		logx.WithContext(ctx).Errorf("delete cache error:%+v", err)
	}
    {{end}}

    return result.RowsAffected, nil
}
