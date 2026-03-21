// Update 通过主键id更新指定字段，零值不可更新，返回受影响行数
func (m *default{{.upperStartCamelObject}}Model) Update(ctx context.Context, id int64, data *{{.upperStartCamelObject}}) (int64, error) {
   logx.WithContext(ctx).Infof("update data:%+v", data)

   if id <= 0 {
      logx.WithContext(ctx).Errorf("update error:%+v", "param invalid")
      return 0, InputParamInvalid
   }

   {{if .withCache}}{{if .containsIndexCache}}
   // 先查询旧数据，用于生成缓存键
   _, err := m.FindOne(ctx, id)
   if err != nil && err != ErrNotFound {
      return 0, err
   }
   {{end}}{{end}}

   result := m.DB.Debug().WithContext(ctx).Where("{{.originalPrimaryKey}} = ?", id).Updates(data)
   if result.Error != nil {
      logx.WithContext(ctx).Errorf("update error:%+v", result.Error)
      return 0, WriteDataFailed
   }

   {{if .withCache}}
   // 删除相关缓存
   {{.keys}}
	if err := m.DelCacheCtx(ctx, userTestIdKey, userTestNameKey, userTestPhoneKey); err != nil {
		logx.WithContext(ctx).Errorf("update cache error:%+v", err)
	}
   {{end}}

   return result.RowsAffected, nil
}
