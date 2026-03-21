// FindOne 通过主键id查找数据
func (m *default{{.upperStartCamelObject}}Model) FindOne(ctx context.Context, {{.lowerStartCamelPrimaryKey}} {{.dataType}}) (*{{.upperStartCamelObject}}, error) {
   logx.WithContext(ctx).Infof("findOne data:%+v", {{.lowerStartCamelPrimaryKey}})

    if {{.lowerStartCamelPrimaryKey}} <= 0 {
      logx.WithContext(ctx).Errorf("findOne error:%+v", "param invalid")
      return nil, InputParamInvalid
   }

   {{if .withCache}}{{.cacheKey}}
   var resp {{.upperStartCamelObject}}
   err := m.QueryRowCtx(ctx, &resp, {{.cacheKeyVariable}}, func(ctx context.Context, conn sqlx.SqlConn, v any) error {
      // 缓存未命中时，使用 GORM 查询数据库
      return m.DB.Debug().WithContext(ctx).Where("{{.originalPrimaryKey}} = ?", {{.lowerStartCamelPrimaryKey}}).First(v).Error
   })
   switch err {
   case nil:
      return &resp, nil
   case sqlc.ErrNotFound:
      return nil, ErrNotFound
   default:
      return nil, err
   }{{else}}
   var result {{.upperStartCamelObject}}
   err := m.DB.Debug().WithContext(ctx).Where("{{.originalPrimaryKey}} = ?", {{.lowerStartCamelPrimaryKey}}).First(&result).Error
   if err != nil {
      if errors.Is(err, gorm.ErrRecordNotFound) {
         return nil, ErrNotFound
      }
      logx.WithContext(ctx).Errorf("findOne error:%+v", err)
      return nil, ReadDataFailed
   }
   return &result, nil
   {{end}}
}