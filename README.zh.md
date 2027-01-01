<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/gormrepo/release.yml?branch=main&label=BUILD)](https://github.com/yylego/gormrepo/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/gormrepo)](https://pkg.go.dev/github.com/yylego/gormrepo)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/gormrepo/main.svg)](https://coveralls.io/github/yylego/gormrepo?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.27%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/gormrepo.svg)](https://github.com/yylego/gormrepo/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/gormrepo)](https://goreportcard.com/report/github.com/yylego/gormrepo)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# 🚀 gormrepo - 基于 GORM 的类型安全 Repo

**gormrepo** 用泛型 repo 包装 GORM：查询条件、排序、新值都用 gormcngen 生成的列来写，列名或值的类型写错，编译就过不去。

> 🌟 **回调拿到的是原生的 `*gorm.DB`，回调里写的就是原生 GORM 代码**

---

## 生态系统

![GORM Type-Safe Ecosystem](https://github.com/yylego/gormcnm/raw/main/assets/gormcnm-ecosystem.svg)

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

---

## 🔄 技术对比

| 生态系统       | Java MyBatis Plus  | Python SQLAlchemy | Go GORM 生态系统 |
| -------------- | ------------------ | ----------------- | ---------------- |
| **类型安全列** | `Example::getName` | `Example.name`    | `cls.Name.Eq()`  |
| **仓储模式**   | ✅ BaseMapper      | ✅ Session API    | ✅ GormRepo      |

---

## 🚀 快速开始

### 安装

```bash
go get github.com/yylego/gormrepo
```

### 完整使用流程

#### 1. 定义模型（支持原生字段）

```go
type Account struct {
    gorm.Model // ID、CreatedAt、UpdatedAt，以及开启软删除的 DeletedAt
    Username string `gorm:"uniqueIndex"`
    Nickname string `gorm:"index"`
    Age      int
}
```

#### 2. 自动生成列结构体（gormcngen）

```go
// 自动生成
func (c *Account) Columns() *AccountColumns {
    return c.TableColumns(gormcnm.NewPlainDecoration())
}

type AccountColumns struct {
    gormcnm.ColumnOperationClass // 嵌入的辅助方法，例如 cls.Kw(...)、cls.Merge(...)
    ID        gormcnm.ColumnName[uint]
    CreatedAt gormcnm.ColumnName[time.Time]
    UpdatedAt gormcnm.ColumnName[time.Time]
    DeletedAt gormcnm.ColumnName[gorm.DeletedAt]
    Username  gormcnm.ColumnName[string]
    Nickname  gormcnm.ColumnName[string]
    Age       gormcnm.ColumnName[int]
}

// TableColumns 按装饰给出列，例如联表时带上表名：accounts.id
func (c *Account) TableColumns(decoration gormcnm.ColumnNameDecoration) *AccountColumns {
    return &AccountColumns{
        ID:        gormcnm.Cmn(c.ID, "id", decoration),
        CreatedAt: gormcnm.Cmn(c.CreatedAt, "created_at", decoration),
        UpdatedAt: gormcnm.Cmn(c.UpdatedAt, "updated_at", decoration),
        DeletedAt: gormcnm.Cmn(c.DeletedAt, "deleted_at", decoration),
        Username:  gormcnm.Cmn(c.Username, "username", decoration),
        Nickname:  gormcnm.Cmn(c.Nickname, "nickname", decoration),
        Age:       gormcnm.Cmn(c.Age, "age", decoration),
    }
}
```

#### 3. 创建 Repo

```go
// 创建 repo，传入列定义
repo := gormrepo.NewRepo(&Account{}, (&Account{}).Columns())

// gormrepo/gormclass 简洁写法
repo := gormrepo.NewRepo(gormclass.Use(&Account{}))
```

#### 方法名里的字母

有些方法名以大写字母结尾，每个字母只有一个意思：

| 字母 | 代表              | 含义                                        | 例子       |
| ---- | ----------------- | ------------------------------------------- | ---------- |
| `M`  | Map               | 新值用 `ColumnValueMap` 来传                | `UpdatesM` |
| `O`  | Object            | 传一个对象，靠它的主键定位记录              | `UpdatesO` |
| `W`  | Where             | 传 where 条件                               | `DeleteW`  |
| `N`  | N 条              | 最多返回 N 条记录                           | `FindN`    |
| `E`  | `ErrorOrNotExist` | 返回 `*ErrorOrNotExist`，能看出记录是否存在 | `FirstE`   |

字母可以连着用：`DeleteOWE` 就是传对象、传 where 条件，返回 `*ErrorOrNotExist`。`M` 不是指 model：model 是类型，创建 repo 时通过泛型确定；object 是值，调用时作为参数传递。

用字母是为了让名字简短。如果不用字母，同一个方法的名字就要写成第二行那么长：

```text
DeleteOWE
DeleteByObjectAndWhereReturnErrorOrNotExist
```

#### 4. 查询记录

```go
// 经典 GORM
var alice Account
err := db.Where("username = ?", "alice").First(&alice).Error

// gormrepo - First
account, err := repo.With(ctx, db).First(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq("alice"))
})

// gormrepo - FirstE (返回 ErrorOrNotExist)
account, erb := repo.With(ctx, db).FirstE(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq("alice"))
})

// gormrepo - Find
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18))
})

// gormrepo - FindN（取前 N 条）
accounts, err := repo.With(ctx, db).FindN(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    func(cls *AccountColumns) gormcnm.Ordering {
        return cls.Age.Ob("DESC")
    },
    10,
)

// gormrepo - FindAll（查全部记录，不带条件）
accounts, err := repo.With(ctx, db).FindAll()

// gormrepo - FindWithOrdering（带排序）
accounts, err := repo.With(ctx, db).FindWithOrdering(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    func(cls *AccountColumns) gormcnm.Ordering {
        return cls.ID.Ob("DESC")
    },
)

// gormrepo - FindPage
accounts, err := repo.With(ctx, db).FindPage(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    func(cls *AccountColumns) gormcnm.Ordering {
        return cls.ID.Ob("DESC")
    },
    &gormrepo.Pagination{
        Limit:  10,
        Offset: 0,
    },
)

// gormrepo - FindPageAndCount（每页 20 条，第 3 页偏移 40 条）
page, err := gormrepo.NewPagination(3, 20)
if err != nil {
    return err
}
accounts, count, err := repo.With(ctx, db).FindPageAndCount(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Between(18, 65))
    },
    func(cls *AccountColumns) gormcnm.Ordering {
        return cls.ID.Ob("DESC")
    },
    page,
)
if err != nil {
    return err
}
pageCount := page.PageCount(count) // 41 条记录是 3 页

// gormrepo - FindWithPagingAndCount（分页写成自定义回调，同时返回不分页时的总数）
accounts, count, err := repo.With(ctx, db).FindWithPagingAndCount(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    func(cls *AccountColumns) gormcnm.Ordering {
        return cls.Age.Ob("DESC")
    },
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Limit(10)
    },
)

// gormrepo - Count
count, err := repo.With(ctx, db).Count(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18))
})

// gormrepo - Exist
exist, err := repo.With(ctx, db).Exist(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq("alice"))
})

// gormrepo - Pluck（取一列的值，结果类型由列决定：这里是 []string）
names, err := repo.With(ctx, db).Pluck(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    func(cls *AccountColumns) gormcnm.ColumnName[string] {
        return cls.Username
    },
)

// 结果行，不是表：跟模型放在一起，同样生成列
type AccountInfo struct {
    ID       uint
    Username string
}
type AgeCount struct {
    Age          int
    AccountCount int64
}

// gormrepo - Scan（把结果行扫描到结构体，适合 Select / Joins / Group）
infos, err := repo.With(ctx, db).Scan[AccountInfo](func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Select(cls.ID.Name(), cls.Username.Name()).Where(cls.Age.Gte(18))
})

// gormrepo - ScanList（返回结果列表，回调同时获得结果结构体的列）
ageCounts, err := repo.With(ctx, db).ScanList[AgeCount](func(db *gorm.DB, cls *AccountColumns, res *AgeCountColumns) *gorm.DB {
    return db.Select(res.Merge(cls.Age.Name(), res.CountAs(res.AccountCount.Name()))).
              Group(cls.Age.Name()).
              Order(res.AccountCount.Desc())
})

// gormrepo - ScanItem（返回恰好一条结果，回调同时获得结果结构体的列）
ageCount, err := repo.With(ctx, db).ScanItem[AgeCount](func(db *gorm.DB, cls *AccountColumns, res *AgeCountColumns) *gorm.DB {
    return db.Select(res.Merge(cls.Age.Name(), res.CountAs(res.AccountCount.Name()))).
              Where(cls.Age.Eq(18)).
              Group(cls.Age.Name())
})

// gormrepo - ScanOne（查一个值，如聚合结果；查不到行或查出多行都报错）
maxAge, err := repo.With(ctx, db).ScanOne[int](func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Select(cls.Age.COALESCE().Max())
})

// gormrepo - Where 条件: Eq, Ne, Gt, Lt, Gte, Lte
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gt(18)).    // age > 18
              Where(cls.Age.Lt(60)).    // age < 60
              Where(cls.Age.Ne(30))     // age != 30
})

// gormrepo - Like / NotLike
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Nickname.Like("%test%")).
              Where(cls.Username.NotLike("%admin%"))
})

// gormrepo - In / NotIn
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.ID.In([]uint{1, 2, 3})).
              Where(cls.Age.NotIn([]int{18, 19, 20}))
})

// gormrepo - Between / NotBetween
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Between(20, 40)).
              Where(cls.ID.NotBetween(100, 200))
})

// gormrepo - IsNull / IsNotNull
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Nickname.IsNotNull())
})

// gormrepo - Or 条件
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18)).
              Or(cls.Nickname.Eq("vip"))
})

// gormrepo - Order / Select
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18)).
              Order(cls.Age.Desc()).
              Select(cls.ID.Name(), cls.Username.Name())
})
```

#### 查询操作

| 方法                     | 参数                                                  | 返回值                   | 描述                                                                            |
| ------------------------ | ----------------------------------------------------- | ------------------------ | ------------------------------------------------------------------------------- |
| `First`                  | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `*MOD, error`            | 查询第一个匹配记录                                                              |
| `FirstE`                 | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `*MOD, *ErrorOrNotExist` | 查询首条或返回不存在标识                                                        |
| `Find`                   | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `[]*MOD, error`          | 查询所有匹配记录                                                                |
| `FindAll`                | (无)                                                  | `[]*MOD, error`          | 查全部记录                                                                      |
| `FindAllWithOrdering`    | `ordering`                                            | `[]*MOD, error`          | 带排序查全部记录                                                                |
| `FindN`                  | `where, ordering, size`                               | `[]*MOD, error`          | 取前 N 条匹配记录。条数为零时返回空切片，为 -1 时不限条数，小于 -1 时返回错误。 |
| `FindWithOrdering`       | `where, ordering`                                     | `[]*MOD, error`          | 带排序查询所有匹配记录                                                          |
| `FindWithPagingAndCount` | `where, ordering, paging`                             | `[]*MOD, int64, error`   | 自定义分页回调，带总数                                                          |
| `FindPage`               | `where, ordering, pagination`                         | `[]*MOD, error`          | 分页查询                                                                        |
| `FindPageAndCount`       | `where, ordering, pagination`                         | `[]*MOD, int64, error`   | 分页查询带总数                                                                  |
| `Count`                  | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `int64, error`           | 统计匹配的记录数，跟 GORM 的 `Count` 一样：只选一列时，该列为 `NULL` 的行不计数 |
| `Exist`                  | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `bool, error`            | 检查是否有结果行，保留 `SELECT` 和 `HAVING`                                     |
| `Pluck[T]`               | `where, column`                                       | `[]T, error`             | 取某一列的值                                                                    |
| `Scan[T]`                | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `[]T, error`             | 结果行扫描到结构体 T                                                            |
| `ScanList[RES]`          | `where func(db *gorm.DB, cls CLS, res CLSR) *gorm.DB` | `[]RES, error`           | 返回列表，回调提供结果列                                                        |
| `ScanItem[RES]`          | `where func(db *gorm.DB, cls CLS, res CLSR) *gorm.DB` | `RES, error`             | 返回恰好一条结果，回调提供结果列                                                |
| `ScanOne[T]`             | `where func(db *gorm.DB, cls CLS) *gorm.DB`           | `T, error`               | 查一个值，不是一行就报错                                                        |

`ScanList` 和 `ScanItem` 都是 `GormRepo` 的方法，结果类型需要列定义（例如 `AgeCountColumns`），可以通过 gormcngen 生成。`ScanItem` 遇到零行或多行都会报错。`Scan` 和 `ScanOne` 可以直接使用没有列定义的结果类型。

排序的传法：取前 N 条或分页的方法（`FindN`、`FindPage`、`FindPageAndCount`、`FindWithPagingAndCount`）都把排序作为必填参数，因为不排序的话，前 N 条是哪几条数据库不保证，翻页时数据也可能重复或漏掉。普通分页用 `FindPageAndCount`；分页部分要写逻辑时用 `FindWithPagingAndCount`（例如只有传了页码才分页），它的分页回调拿到已经带上条件和排序的 `*gorm.DB`，在上面加 `Limit` / `Offset`。`FindWithOrdering` 是带排序的 `Find`，`FindAllWithOrdering` 是带排序的 `FindAll`。其余方法跟原生 GORM 一样，要排序就在 where 回调里写 `db.Order(cls.Age.Desc())`。

`FindWithPagingAndCount` 也支持通过 `db.Scopes` 分页。总数是 where 回调查出的行数，不包含分页回调，所以筛选条件都写在 where 回调里。`Limit` / `Offset` 写在分页回调里，不要写进 where 回调，否则总数也会跟着变少。普通 `SELECT` 按符合条件的记录计数，即使所选列含有 `NULL`。有 `GROUP BY` 或 `DISTINCT` 时保留所选表达式，统计查询结果的行数。`Pagination.Limit` 用正数指定条数，或用 `-1` 取消限制。`Pagination.Offset` 必须为非负数。MySQL 不接受没有 `LIMIT` 的 `OFFSET`，所以使用 MySQL 时，`Offset` 大于 0 就要给 `Limit` 填正数。

#### 5. 创建记录

```go
// 经典 GORM
err := db.Create(&Account{
    Username: "bob",
    Nickname: "Bob",
    Age:      25,
}).Error

// gormrepo
err := repo.With(ctx, db).Create(&Account{
    Username: "bob",
    Nickname: "Bob",
    Age:      25,
})

// gormrepo - Creates（传切片的地址，跟 GORM 的 db.Create(&accounts) 一样）
accounts := []*Account{
    {
        Username: "chloe",
    },
    {
        Username: "david",
    },
}
err := repo.With(ctx, db).Creates(&accounts)

// gormrepo - CreateInBatches（插入很多条，每条 SQL 插 batchSize 条）
err := repo.With(ctx, db).CreateInBatches(accounts, 100)
```

#### 创建操作

| 方法              | 参数                        | 返回值  | 描述                             |
| ----------------- | --------------------------- | ------- | -------------------------------- |
| `Create`          | `object *MOD`               | `error` | 创建新记录                       |
| `Creates`         | `objects *[]*MOD`           | `error` | 批量创建记录                     |
| `CreateInBatches` | `objects []*MOD, batchSize` | `error` | 分批创建记录，每批条数必须大于零 |
| `Save`            | `object *MOD`               | `error` | 插入或更新记录                   |
| `Saves`           | `objects *[]*MOD`           | `error` | 批量插入或更新记录               |

`Creates` 和 `Saves` 传的是切片的地址：搭配 `clause.Returning{}` 时 GORM 会把切片改写成数据库返回的记录，例如再配上 `OnConflict{DoNothing: true}`，切片就缩成实际插入的那几条。`CreateInBatches` 传切片本身，长度不变；同样搭配这两个子句时，切片里可能有重复的记录，不要再读它，要拿到实际插入的记录请用 `Creates`。

`Save` 沿用 GORM 的插入或更新语义。未显式指定 `Select` 时，更新成功但影响零行，GORM 会尝试插入并处理主键冲突。这一步可能更新原条件范围外的记录。需要同时按主键和附加条件更新时，用 `UpdatesOW`。

#### 6. 更新记录

```go
// 经典 GORM
err := db.Model(&Account{}).Where("id = ?", 1).Updates(map[string]any{"age": 26}).Error

// gormrepo - Update（更新一列）
err := repo.With(ctx, db).Update(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.ID.Eq(1))
    },
    func(cls *AccountColumns) (string, any) {
        return cls.Age.Kv(26)
    },
)

// gormrepo - Updates（原生的 map[string]any，跟 GORM 写法一样）
err := repo.With(ctx, db).Updates(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.ID.Eq(1))
    },
    func(cls *AccountColumns) map[string]any {
        return cls.Kw(cls.Age.Kv(26)).
                  Kw(cls.Nickname.Kv("NewNick")).
                  AsMap()
    },
)

// gormrepo - UpdatesM（使用 ColumnValueMap，每个值都有类型检查，推荐写法）
err := repo.With(ctx, db).UpdatesM(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.ID.Eq(1))
    },
    func(cls *AccountColumns) gormcnm.ColumnValueMap {
        return cls.Kw(cls.Age.Kv(26)).
                  Kw(cls.Nickname.Kv("NewNick"))
    },
)

// gormrepo - UpdatesO (通过主键)
account := &Account{
    ID: 1,
}
err := repo.With(ctx, db).UpdatesO(account, func(cls *AccountColumns) gormcnm.ColumnValueMap {
    return cls.Kw(cls.Age.Kv(26))
})

// gormrepo - UpdatesOW (组合条件)
account := &Account{
    ID: 1,
}
err := repo.With(ctx, db).UpdatesOW(
    account,
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Lt(30))
    },
    func(cls *AccountColumns) gormcnm.ColumnValueMap {
        return cls.Kw(cls.Age.Kv(26))
    },
)
```

#### 更新操作

| 方法        | 参数                       | 返回值  | 描述                                     |
| ----------- | -------------------------- | ------- | ---------------------------------------- |
| `Update`    | `where, newValue`          | `error` | 更新单个字段                             |
| `Updates`   | `where, newValues`         | `error` | 更新多个字段                             |
| `UpdatesM`  | `where, newValues`         | `error` | 使用 ColumnValueMap 更新 (M=Map)         |
| `UpdatesO`  | `object, newValues`        | `error` | 通过主键更新 (O=Object)                  |
| `UpdatesOW` | `object, where, newValues` | `error` | 按主键加附加条件更新 (O=Object, W=Where) |

#### 7. 删除记录

```go
// 经典 GORM
err := db.Where("id = ?", 1).Delete(&Account{}).Error

// gormrepo - Delete (通过实例)
account := &Account{
    ID: 1,
}
err := repo.With(ctx, db).Delete(account)

// gormrepo - DeleteW (通过条件)
err := repo.With(ctx, db).DeleteW(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.ID.Eq(1))
})

// gormrepo - DeleteOW (实例 + 条件)
account := &Account{
    ID: 1,
}
err := repo.With(ctx, db).DeleteOW(account, func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Lt(30))
})
```

#### 删除操作

| 方法       | 参数                                                     | 返回值  | 描述                     |
| ---------- | -------------------------------------------------------- | ------- | ------------------------ |
| `Delete`   | `object *MOD`                                            | `error` | 通过主键删除记录         |
| `DeleteW`  | `where func(db *gorm.DB, cls CLS) *gorm.DB`              | `error` | 通过条件删除记录         |
| `DeleteOW` | `object *MOD, where func(db *gorm.DB, cls CLS) *gorm.DB` | `error` | 按主键加附加条件删除记录 |

`UpdatesO`、`UpdatesOW`、`Delete`、`DeleteOW` 靠主键定位一条记录，执行 SQL 前会先检查。主键为零值时返回 `gorm.ErrPrimaryKeyRequired`，因为 GORM 会把它从 WHERE 里去掉，剩下的条件会匹配到更多行。联合主键时，更新要求每个字段都填，删除只要求至少填一个：GORM 删除时带着整组主键去找，零值也算在内。要更新主键里带零值的行，用 `Updates`，在 `where` 里写全主键的各列。

更新、删除没有匹配到任何行时不会报错，跟 GORM 一样。想知道有没有匹配到，就用名字后面加 `E` 的方法：`UpdateE`、`UpdatesE`、`UpdatesME`、`UpdatesOE`、`UpdatesOWE`、`DeleteE`、`DeleteWE`、`DeleteOWE`。参数不变，跟 `FirstE` 一样返回 `*ErrorOrNotExist`：

```go
if erb := repo.With(ctx, db).DeleteWE(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.ID.Eq(1))
}); erb != nil {
    if erb.NotExist {
        // 没有匹配到任何行：记录不在，例如刚刚被别人删除
    }
    // erb.Cause 是具体的错误
}
```

如果查不到要回一个业务错误，别的错误原样往上传，先判断 `erb != nil`，再写 `return erb.ResolveCause(ErrArticleNotFound)`：记录不存在时得到 `ErrArticleNotFound`，其余情况得到 `erb.Cause`。`erb` 为 `nil` 时会 panic，因为成功时没有错误可报。

MySQL 的更新默认数的是值有变化的行，再写一遍同样的值，也会报成 `NotExist`。在 DSN 里加上 `clientFoundRows=true`，就按匹配到的行来数。PostgreSQL 和 SQLite 不用设置。如果要更新的值里一列都没有，GORM 就没有语句可发，这组方法会报错，`NotExist` 为 `false`，因为这说明不了记录在不在。

在 `UpdatesOW` 和 `DeleteOW` 里写“或者”条件，推荐用 gormcnm 的 `Qx`：`db.Scopes(gormcnm.Qx(cls.Username.Eq("a")).OR(gormcnm.Qx(cls.Username.Eq("b"))).Scope())`。`OR` 会自动加括号，而且 `cls` 的字段名写错、值的类型不对，编译时就能发现。如果写成 `db.Where(a).Or(b)`，GORM 追加主键时不会加括号，SQL 变成 `a OR b AND id = 1`，符合 `a` 的每一行都会被改掉。

在 GORM 默认设置下，`DeleteW` 缺少筛选条件时会返回 `gorm.ErrMissingWhereClause`，调用 `Unscoped()` 也一样。GORM 的 `AllowGlobalUpdate` 选项允许无条件删除。

#### 8. 自定义操作

遇到未涵盖的操作，使用 `Invoke`（整条 GORM 链都写在回调里）或 `Where`（返回带上条件的 `*gorm.DB`）。这两个方法拿到的 `*gorm.DB` 没有设置 `Model`，链的末尾是 `Update` / `Updates` / `Count` / `Pluck` 这类需要知道表的操作，或者要把 `*gorm.DB` 当子查询放进 `IN (?)` 时，先调用 `Modeled()`（等同于 `db.Model(&Account{})`）：

```go
// Invoke - 批量更新
err := repo.With(ctx, db).Modeled().Invoke(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18)).Update(cls.Nickname.Name(), "adult")
})

// Invoke - 字段自增
err := repo.With(ctx, db).Modeled().Invoke(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.ID.Eq(1)).
        Update(cls.Age.Name(), gorm.Expr(cls.Age.Name()+" + ?", 1))
})

// Invoke - 复杂条件
err := repo.With(ctx, db).Modeled().Invoke(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Between(18, 60)).
        Where(cls.Nickname.IsNotNull()).
        Updates(map[string]any{
            cls.Nickname.Name(): "active",
        })
})

// Where - 拿到带上条件的 *gorm.DB，接着写原生 GORM
var count int64
err := repo.With(ctx, db).Modeled().Where(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18))
}).Count(&count).Error

// Where - 放进 IN (?) 的子查询
adultUsernames := repo.With(ctx, db).Modeled().Where(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Select(cls.Username.Name()).Where(cls.Age.Gte(18))
})
accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Name()+" IN (?)", adultUsernames)
})
```

#### 调用操作

| 方法      | 参数                                        | 返回值      | 描述                                |
| --------- | ------------------------------------------- | ----------- | ----------------------------------- |
| `Invoke`  | `run func(db *gorm.DB, cls CLS) *gorm.DB`   | `error`     | 执行自定义操作                      |
| `Where`   | `where func(db *gorm.DB, cls CLS) *gorm.DB` | `*gorm.DB`  | 加上条件，返回原生 db               |
| `Modeled` | (无)                                        | `*GormRepo` | 设好 `db.Model(new(MOD))` 的新 repo |

#### 9. 使用 Clauses 实现 Upsert

使用 `Clauses` 或 `Clause` 实现 upsert（冲突时插入或更新）。冲突列用 `cls.ClauseColumns(...)`，要更新的列名用 `cls.ColumnNames(...)`，这两个方法由列结构体自带：

```go
account := &Account{
    Username: "alice",
    Nickname: "Alice",
}

// Clauses - 直接传入 clause.Expression
cls := account.Columns()
err := repo.With(ctx, db).Clauses(clause.OnConflict{
    Columns:   cls.ClauseColumns(cls.Username),
    DoUpdates: clause.AssignmentColumns(cls.ColumnNames(cls.Nickname)),
}).Create(account)

// Clause - 类型安全，使用列定义构建
err := repo.With(ctx, db).Clause(func(cls *AccountColumns) clause.Expression {
    return clause.OnConflict{
        Columns:   cls.ClauseColumns(cls.Username),
        DoUpdates: clause.AssignmentColumns(cls.ColumnNames(cls.Nickname)),
    }
}).Create(account)

// 批量 upsert，使用 Clause + Creates
accounts := []*Account{
    {
        Username: "user1",
        Nickname: "nick1",
    },
    {
        Username: "user2",
        Nickname: "nick2",
    },
}
err := repo.With(ctx, db).Clause(func(cls *AccountColumns) clause.Expression {
    return clause.OnConflict{
        Columns:   cls.ClauseColumns(cls.Username),
        DoUpdates: clause.AssignmentColumns(cls.ColumnNames(cls.Nickname)),
    }
}).Creates(&accounts)
```

#### 子句操作

| 方法      | 参数                              | 返回值      | 描述                  |
| --------- | --------------------------------- | ----------- | --------------------- |
| `Clauses` | `clauses ...clause.Expression`    | `*GormRepo` | 添加子句并返回新 repo |
| `Clause`  | `func(cls CLS) clause.Expression` | `*GormRepo` | 使用列定义构建子句    |

#### 10. Unscoped（永久删除 / 绕过软删除）

使用 `Unscoped()` 绕过软删除作用域，通过方法链返回新的 repo 实例：

```go
// 永久删除——绕过软删除，从数据库中彻底移除
err := repo.With(ctx, db).Unscoped().DeleteW(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq(username))
})

// 查询已软删除的记录
accounts, err := repo.With(ctx, db).Unscoped().Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Username.Eq(username))
})
```

| 方法       | 参数 | 返回值      | 描述                         |
| ---------- | ---- | ----------- | ---------------------------- |
| `Unscoped` | (无) | `*GormRepo` | 通过链式调用禁用软删除作用域 |

#### 11. 可复用的 scope

把条件、排序或分页写成一次 GORM scope，任何查询都能通过 `db.Scopes` 加上它：

```go
adult := repo.NewScope(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Where(cls.Age.Gte(18))
})
ageDescScope := repo.NewOrderingScope(func(cls *AccountColumns) gormcnm.Ordering {
    return cls.Age.Ob("desc")
})

accounts, err := repo.With(ctx, db).Find(func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
    return db.Scopes(adult, ageDescScope)
})
```

| 方法               | 参数                                        | 返回值          | 描述             |
| ------------------ | ------------------------------------------- | --------------- | ---------------- |
| `NewScope`         | `where func(db *gorm.DB, cls CLS) *gorm.DB` | `ScopeFunction` | 带列定义的 scope |
| `NewOrderingScope` | `ordering func(cls CLS) gormcnm.Ordering`   | `ScopeFunction` | 排序 scope       |
| `NewPaginateScope` | `ordering, pagination *Pagination`          | `ScopeFunction` | 排序加分页 scope |

#### 12. 联表查询（gormjoin）

`gormjoin` 只负责连表：传两个表 repo 和连接条件，它给出 JOIN 语句和要选的列，其余交给 GORM，以 `*gorm.DB` 为纽带。表 repo 给出带表名的列，例如 `students.id`。结果结构体也用 gormcngen 生成列，起别名时直接指向结果的列，类型对不上编译就报错：

```go
type StudentScore struct { // 结果行，生成列后得到 StudentScoreColumns
    StudentName string
    Subject     string
    Points      int
}

studentRepo := gormtablerepo.NewRepo(gormclass.UseTable(&Student{}))
scoreRepo := gormtablerepo.NewRepo(gormclass.UseTable(&Score{}))

join := gormjoin.LeftJoin(studentRepo, scoreRepo, func(student *StudentColumns, score *ScoreColumns) []string {
    return []string{score.StudentID.OnEq(student.ID)}
})

var rows []StudentScore
err := db.Model(&Student{}).
    Joins(join.Stmt()).
    Select(join.Names[StudentScore](func(student *StudentColumns, score *ScoreColumns, res *StudentScoreColumns) []string {
        return []string{
            student.Name.AsName(res.StudentName),
            score.Subject.AsName(res.Subject),
            score.Points.AsName(res.Points),
        }
    })).
    Scopes(scoreRepo.Base().NewScope(func(db *gorm.DB, cls *ScoreColumns) *gorm.DB {
        return db.Where(cls.Points.Gte(60))
    })).
    Scan(&rows).Error
// SELECT students.name as student_name,scores.subject as subject,scores.points as points FROM `students`
// LEFT JOIN scores ON scores.student_id=students.id WHERE scores.points>=60
```

连三张表就是两段两表连接：每段的 `Stmt()` 各用一次 `Joins`，每段的 `Names` 用 `slices.Concat` 拼起来，见 [example09](internal/examples/example09)。软删除照 GORM 的规矩：GORM 通过 `db.Model` 给第一张表加，被连的表需要时自己写在连接条件里，例如 `score.DeletedAt.IsNull()`。[example10](internal/examples/example10) 对比 gormjoin 和 GORM 的 `Preload`。

| 函数 / 方法                            | 参数                                      | 返回       | 说明                       |
| -------------------------------------- | ----------------------------------------- | ---------- | -------------------------- |
| `LeftJoin` / `RightJoin` / `InnerJoin` | `repo1, repo2, func(cls1, cls2) []string` | `*Join`    | 把 repo2 连到 repo1 上     |
| `CrossJoin`                            | `repo1, repo2`                            | `*Join`    | CROSS JOIN，不带连接条件   |
| `New`                                  | `repo1, joinType, repo2, onFunc`          | `*Join`    | 指定连接类型               |
| `(*Join).Stmt`                         | (无)                                      | `string`   | JOIN 语句，传给 `db.Joins` |
| `(*Join).Names[RES]`                   | `func(cls1, cls2, res) []string`          | `[]string` | 要选的列，传给 `db.Select` |

标准 SQL 的 CROSS JOIN 不带 ON 条件（PostgreSQL 不认 `CROSS JOIN ... ON`），所以 `CrossJoin` 只传两个 repo：

```go
join := gormjoin.CrossJoin(studentRepo, scoreRepo)
// join.Stmt() 得到：CROSS JOIN scores
```

#### 13. GormWrap（返回 `*gorm.DB`）

`repo.With(ctx, db)` / `repo.Repo(db)` 得到 `GormRepo`，方法返回 `(结果, error)`。`repo.Wrap(ctx, db)` / `repo.Gorm(db)` 得到 `GormWrap`：参数相同，每个方法跟 GORM 一样返回 `*gorm.DB`，可以直接读 `RowsAffected`；它的 `First` / `Find` 跟 GORM 一样接收 dest 参数。两种仓储都保留传给构造入口的 `db` 上已有的条件，每次操作追加的条件只在该次操作生效。`GormWrap` 只对应 GORM 自己的方法，额外的便利（如 `FindWithOrdering`、`FindWithPagingAndCount`、`Count`、`Exist`、`Pluck`、`Scan...`，以及名字以 `E` 结尾的方法）都在 `GormRepo` 上：

```go
res := repo.Wrap(ctx, db).Update(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    func(cls *AccountColumns) (string, any) {
        return cls.Nickname.Kv("adult")
    },
)
// res.Error, res.RowsAffected

var accounts []*Account
err := repo.Wrap(ctx, db).Find(
    func(db *gorm.DB, cls *AccountColumns) *gorm.DB {
        return db.Where(cls.Age.Gte(18))
    },
    &accounts,
).Error
```

| 方法                        | 所属                    | 返回值                    | 描述                      |
| --------------------------- | ----------------------- | ------------------------- | ------------------------- |
| `With(ctx, db)`             | `Repo`                  | `*GormRepo`               | 带上下文和 db 的 repo     |
| `Repo(db)`                  | `Repo`                  | `*GormRepo`               | 带 db 的 repo             |
| `Wrap(ctx, db)`             | `Repo`                  | `*GormWrap`               | 带上下文和 db 的 wrap     |
| `Gorm(db)`                  | `Repo`                  | `*GormWrap`               | 带 db 的 wrap             |
| `Gorm()` / `Repo()`         | `GormRepo` / `GormWrap` | `*GormWrap` / `*GormRepo` | 两种形态互转              |
| `WithContext(ctx)`          | `GormRepo` / `GormWrap` | 类型不变                  | 设置上下文                |
| `First(where, dest *MOD)`   | `GormWrap`              | `*gorm.DB`                | 将第一条匹配记录写到 dest |
| `Find(where, dest *[]*MOD)` | `GormWrap`              | `*gorm.DB`                | 将匹配的记录写到 dest     |

---

## 📝 完整示例

查看 [examples](internal/examples) 目录获取完整集成示例。

---

## 关联项目

探索完整的 GORM 生态系统集成包：

### 核心生态

- **[gormcnm](https://github.com/yylego/gormcnm)** - GORM 基础层，提供类型安全的列操作和条件构建
- **[gormcngen](https://github.com/yylego/gormcngen)** - 使用 AST 的代码生成引擎，支持类型安全的 GORM 操作
- **[gormrepo](https://github.com/yylego/gormrepo)** - 仓储模式实现，遵循 GORM 最佳实践（当前项目）
- **[gormmom](https://github.com/yylego/gormmom)** - 检查用母语写字段的 GORM 模型，确保数据库里的名字合规
- **[gormzhcn](https://github.com/yylego/gormzhcn)** - 完整的 GORM 中文编程接口

每个包针对 GORM 开发的不同方面，从本地化到类型安全操作和代码生成。

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
