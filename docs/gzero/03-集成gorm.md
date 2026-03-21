## 修改goctl模版集成gorm

1. 安装gorm
```shell
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql
```

2. 修改goctl 模版集成 Gorm
通过修改goctl 模版集成 Gorm 方式来替换原生 goctl model 生成的模型实现, 官方文档：https://go-zero.dev/zh-cn/reference/customization/template/

初始化模版,会将模版文件储存到本地
```shell
goctl template init

# `/Users/xxx/.goctl/1.9.2`
```
包含如下模版文件：
```text
├── api
│   ├── config.tpl
│   ├── context.tpl
│   ├── etc.tpl
│   ├── handler.tpl
│   ├── handler_test.tpl
│   ├── integration_test.tpl
│   ├── logic.tpl
│   ├── logic_test.tpl
│   ├── main.tpl
│   ├── middleware.tpl
│   ├── route-addition.tpl
│   ├── routes.tpl
│   ├── sse_handler.tpl
│   ├── sse_logic.tpl
│   ├── svc_test.tpl
│   ├── template.tpl
│   └── types.tpl
├── docker
│   └── docker.tpl
├── gateway
│   ├── etc.tpl
│   └── main.tpl
├── kube
│   ├── deployment.tpl
│   └── job.tpl
├── model
│   ├── customized.tpl                      
│   ├── delete.tpl                          
│   ├── err.tpl                             
│   ├── field.tpl                           
│   ├── find-one-by-field-extra-method.tpl  
│   ├── find-one-by-field.tpl
│   ├── find-one.tpl
│   ├── import-no-cache.tpl
│   ├── import.tpl
│   ├── insert.tpl
│   ├── interface-delete.tpl
│   ├── interface-find-one-by-field.tpl
│   ├── interface-find-one.tpl
│   ├── interface-insert.tpl
│   ├── interface-update.tpl
│   ├── model-gen.tpl
│   ├── model-new.tpl
│   ├── model.tpl
│   ├── table-name.tpl
│   ├── tag.tpl
│   ├── types.tpl
│   ├── update.tpl
│   └── var.tpl
├── mongo
│   ├── err.tpl
│   ├── model.tpl
│   ├── model_custom.tpl
│   └── model_types.tpl
├── newapi
│   └── newtemplate.tpl
└── rpc
    ├── call.tpl
    ├── config.tpl
    ├── etc.tpl
    ├── logic-func.tpl
    ├── logic.tpl
    ├── main.tpl
    ├── server-func.tpl
    ├── server.tpl
    ├── svc.tpl
    └── template.tpl


```
 
`import.tpl` 添加gorm

```text
import (
	...
	"github.com/zeromicro/go-zero/core/logx"
	
	{{.third}}
	"gorm.io/gorm"
)

```

`types.tpl` 添加gorm, 修改default{{.upperStartCamelObject}}Model 结构体
```text
	default{{.upperStartCamelObject}}Model struct {
		DB *gorm.DB  // 加入gorm.DB
		{{if .withCache}}sqlc.CachedConn{{else}}conn sqlx.SqlConn{{end}}
		table string
	}
```

`model-new.tpl` 添加gorm
```text

func new{{.upperStartCamelObject}}Model(conn *gorm.DB, connS sqlx.SqlConn{{if .withCache}}, c cache.CacheConf, opts ...cache.Option{{end}}) *default{{.upperStartCamelObject}}Model {
	return &default{{.upperStartCamelObject}}Model{
		DB: conn,
		{{if .withCache}}CachedConn: sqlc.NewConn(connS, c, opts...){{else}}conn:connS{{end}},
		table:      {{.table}},
	}
}

```

`model.tpl` 添加gorm
```text
package {{.pkg}}
{{if .withCache}}
import (
	"gorm.io/gorm"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)
{{else}}

import (
	"gorm.io/gorm"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)
{{end}}
var _ {{.upperStartCamelObject}}Model = (*custom{{.upperStartCamelObject}}Model)(nil)

type (
	// {{.upperStartCamelObject}}Model is an interface to be customized, add more methods here,
	// and implement the added methods in custom{{.upperStartCamelObject}}Model.
	{{.upperStartCamelObject}}Model interface {
		{{.lowerStartCamelObject}}Model
		{{if not .withCache}}withSession(session sqlx.Session) {{.upperStartCamelObject}}Model{{end}}
	}

	custom{{.upperStartCamelObject}}Model struct {
		*default{{.upperStartCamelObject}}Model
	}
)

// New{{.upperStartCamelObject}}Model returns a model for the database table.
func New{{.upperStartCamelObject}}Model(conn *gorm.DB, connS sqlx.SqlConn{{if .withCache}}, c cache.CacheConf, opts ...cache.Option{{end}}) {{.upperStartCamelObject}}Model {
	return &custom{{.upperStartCamelObject}}Model{
		default{{.upperStartCamelObject}}Model: new{{.upperStartCamelObject}}Model(conn, connS{{if .withCache}}, c, opts...{{end}}),
	}
}

{{if not .withCache}}
func (m *custom{{.upperStartCamelObject}}Model) withSession(session sqlx.Session) {{.upperStartCamelObject}}Model {
    return New{{.upperStartCamelObject}}Model(sqlx.NewSqlConnFromSession(session))
}
{{end}}
```

`interface-insert.tpl` 添加 gorm
在增删改查的接口中，对返回值做修改
```text
    Insert(ctx context.Context, data *{{.upperStartCamelObject}}) (int64, error)
```

`interface-delete.tpl` 添加 gorm

```text
// 通过主键删除数据，返回受影响的行数
Delete(ctx context.Context, {{.lowerStartCamelPrimaryKey}} {{.dataType}}) (int64, error)
```

`interface-update.tpl` 添加 gorm
```text
Update(ctx context.Context, id int64, {{if .containsIndexCache}}newData{{else}}data{{end}} *{{.upperStartCamelObject}}) (int64, error)
```

`insert.tpl` 添加 gorm
```text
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
	if err := m.DelCacheCtx(ctx, userTestIdKey, userTestNameKey, userTestPhoneKey); err != nil {
		logx.WithContext(ctx).Errorf("update cache error:%+v", err)
	}
    {{end}}
    return result.RowsAffected, nil
}
```

`delete.tpl` 添加 gorm
```text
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
    err := m.DelCacheCtx(ctx, {{.keyValues}})
    if err != nil {
        logx.WithContext(ctx).Errorf("delete cache error:%+v", err)
    }
    {{end}}

    return result.RowsAffected, nil
}

```

`update.tpl` 添加 gorm
```text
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
   err := m.DelCacheCtx(ctx, {{.keyValues}})
   if err != nil {
      logx.WithContext(ctx).Errorf("update cache error:%+v", err)
   }
   {{end}}

   return result.RowsAffected, nil
}

```

`find-one.tpl` 添加 gorm
```text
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
```

`find-one-by-field.tpl` 添加 gorm
```text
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
```

`err.tpl` 添加gorm
```text
package {{.pkg}}

import (
   "errors"
   "gorm.io/gorm"
)

var (
    ErrNotFound = gorm.ErrRecordNotFound
    InputParamInvalid = errors.New("param invalid")
    WriteDataFailed   = errors.New("write data failed")
    ReadDataFailed    = errors.New("read data failed")
)

type Query struct {
   Field     string
   Condition ConditionType
   Value     interface{}
}

type ConditionType string

const (
   ConditionEqual    = "="
   ConditionNotEqual = "<>"
   ConditionGt       = ">"
   ConditionGte      = ">="
   ConditionLt       = "<"
   ConditionLte      = "<="
   ConditionIn       = "IN"
   ConditionNotIn    = "NOT IN"
   ConditionLike     = "LIKE"
)

type Page struct {
   PageIndex int // 页面索引，从0开始
   PageSize  int // 页面条数，默认20，最多100
}

type Order struct {
   Field string
   ASC   bool
}
```

使用goctl 生成新的 model
```shell
goctl model mysql ddl --src usersrv.sql --dir "./models-gorm/" -c --home="/Users/xxx/.goctl
```

--home: 指定的是当前的修改的goctl 模版路径