// FindOneBy{{.upperField}} 通过指定字段查找数据
func (m *default{{.upperStartCamelObject}}Model) FindOneBy{{.upperField}}(ctx context.Context, {{.in}}) (*{{.upperStartCamelObject}}, error) {
   logx.WithContext(ctx).Infof("findOneBy{{.upperField}} data:%+v", {{.lowerStartCamelField}})

   {{if .withCache}}{{.cacheKey}}
   var resp {{.upperStartCamelObject}}
   err := m.QueryRowIndexCtx(ctx, &resp, {{.cacheKeyVariable}}, m.formatPrimary, func(ctx context.Context, conn sqlx.SqlConn, v any) (i any, e error) {
      // 使用 GORM 查询数据
      queryResult := &{{.upperStartCamelObject}}{}
      err := m.DB.Debug().WithContext(ctx).Where("{{.originalField}}", {{.lowerStartCamelField}}).First(queryResult).Error
      if err != nil {
         return nil, err
      }
      // 关键修复：将查询结果赋值给 v
      if result, ok := v.(*{{.upperStartCamelObject}}); ok {
            *result = *queryResult
      }
      // 返回主键值，用于生成主键缓存键
      return queryResult.{{.upperStartCamelPrimaryKey}}, nil
   }, m.queryPrimary)
   switch err {
   case nil:
      return &resp, nil
   case sqlc.ErrNotFound:
      return nil, ErrNotFound
   default:
      logx.WithContext(ctx).Errorf("findOneBy{{.upperField}} error:%+v", err)
      return nil, err
   }
   {{else}}
   var result {{.upperStartCamelObject}}
   err := m.DB.Debug().WithContext(ctx).Where("{{.originalField}}", {{.lowerStartCamelField}}).First(&result).Error
   if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
         return nil, ErrNotFound
      }
      logx.WithContext(ctx).Errorf("findOneBy{{.upperField}} error:%+v", err)
      return nil, err
   }
   return &result, nil
   {{end}}
}