package gormrepo

import (
	"math"

	"github.com/pkg/errors"
	"github.com/yylego/gormcnm"
	"gorm.io/gorm"
)

// ScopeFunction is a type alias representing a function that modifies a GORM DB instance
// Used with db.Scopes() to set custom conditions
// See: https://github.com/go-gorm/gorm/blob/c44405a25b0fb15c20265e672b8632b8774793ca/chainable_api.go#L376
//
// ScopeFunction 是表示修改 GORM DB 实例的函数的类型别名
// 与 db.Scopes() 配合使用以设置自定义条件
// 参见：https://github.com/go-gorm/gorm/blob/c44405a25b0fb15c20265e672b8632b8774793ca/chainable_api.go#L376
type ScopeFunction = func(db *gorm.DB) *gorm.DB

// NewScope creates a GORM scope function that applies a custom where condition
// Returns a ScopeFunction that can be used with db.Scopes()
//
// NewScope 创建应用自定义 where 条件的 GORM scope 函数
// 返回可与 db.Scopes() 配合使用的 ScopeFunction
func (repo *BaseRepo[MOD, CLS]) NewScope(where func(db *gorm.DB, cls CLS) *gorm.DB) ScopeFunction {
	return func(db *gorm.DB) *gorm.DB {
		return where(db, repo.cls)
	}
}

// NewOrderingScope creates a GORM scope function that applies an ordering condition
// Returns a ScopeFunction that can be used with db.Scopes() to set the ordering
//
// NewOrderingScope 创建应用排序条件的 GORM scope 函数
// 返回可与 db.Scopes() 配合使用以设置排序的 ScopeFunction
func (repo *BaseRepo[MOD, CLS]) NewOrderingScope(ordering func(cls CLS) gormcnm.Ordering) ScopeFunction {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order(ordering(repo.cls).Ox())
	}
}

// Pagination defines parameters enabling paginated queries
// Limit must be positive or -1 (no limit). Offset must be nonnegative.
// On MySQL set a positive Limit when Offset is above 0, since MySQL takes no OFFSET without LIMIT
//
// Pagination 定义分页查询参数
// Limit 必须为正数或 -1（不限条数），Offset 必须为非负数。
// 使用 MySQL 时，Offset 大于 0 就要给 Limit 填正数，因为 MySQL 不接受没有 LIMIT 的 OFFSET
type Pagination struct {
	Limit  int // Max records to retrieve // 最大检索记录数
	Offset int // Records to skip // 跳过的记录数
}

// NewPagination builds a Pagination from a page, counted from 1, and a page size
// Page 1 with size 20 gives Limit 20 and Offset 0, page 3 gives Offset 40
// A page below 1, a page size below 1, and an offset too big to fit in int each give an error:
// defaults and size limits belong to the code that calls it, such as "size 20 when the client sends none, 200 at most"
//
// NewPagination 用从 1 开始的页码和每页条数构造 Pagination
// 第 1 页、每页 20 条得到 Limit 20、Offset 0，第 3 页得到 Offset 40
// 页码小于 1、每页条数小于 1、偏移大到 int 放不下，都返回错误：
// 默认值和上限由调用方自己定，比如"客户端没传就按 20 条、最多 200 条"
func NewPagination(pageNum, pageSize int) (*Pagination, error) {
	if pageNum < 1 {
		return nil, errors.Errorf("page %d is below 1", pageNum)
	}
	if pageSize < 1 {
		return nil, errors.Errorf("page size %d is below 1", pageSize)
	}
	if pageNum-1 > math.MaxInt/pageSize {
		return nil, errors.Errorf("page %d with page size %d gives an offset that does not fit in int", pageNum, pageSize)
	}
	return &Pagination{
		Limit:  pageSize,
		Offset: (pageNum - 1) * pageSize,
	}, nil
}

// PageCount counts the pages that the given record count makes at this page size, rounding up
// 41 records at Limit 20 make 3 pages, and 0 records make 0 pages
// A Limit below 1 has no page size to count with, so the result is 0
//
// The name comes from the set of values that paging works with. Put them in one struct, and PageCount pairs with PageSize:
//
//	type PageInfo struct {
//		Page      int   // Which page, counted from 1
//		PageSize  int   // Records on each page
//		Count     int64 // Records across the pages
//		PageCount int64 // Pages
//	}
//
// This struct just explains where the name comes from. The package does not define it.
//
// PageCount 按这个每页条数算出给定的记录总数有多少页，向上取整
// 每页 20 条时 41 条记录是 3 页，0 条记录是 0 页
// Limit 小于 1 时没有每页条数可算，结果为 0
//
// 名字来自分页要用到的四个值，并排放在一起，PageCount 跟 PageSize 正好是一对：
//
//	type PageInfo struct {
//		Page      int   // 第几页，从 1 开始
//		PageSize  int   // 每页几条
//		Count     int64 // 一共几条
//		PageCount int64 // 一共几页
//	}
//
// 这个结构体只用来说明名字的由来，包里没有定义它
func (p *Pagination) PageCount(count int64) int64 {
	if p == nil || p.Limit < 1 || count < 1 {
		return 0
	}
	return (count-1)/int64(p.Limit) + 1
}

// validate checks that the page is present and its bounds are valid.
//
// validate 检查分页参数是否存在且取值有效。
func (p *Pagination) validate() error {
	if p == nil {
		return errors.New("pagination is missing")
	}
	if p.Limit == 0 {
		return errors.New("pagination limit is 0, which gives no rows, use -1 to get each row")
	}
	if p.Limit < -1 {
		return errors.Errorf("pagination limit %d is below -1", p.Limit)
	}
	if p.Offset < 0 {
		return errors.Errorf("pagination offset %d must be nonnegative", p.Offset)
	}
	return nil
}

// Scope creates a GORM scope function that applies pagination parameters
// Returns a ScopeFunction that sets limit and offset during pagination
// An invalid page puts an error on the db, with the same checks as FindPage.
//
// Scope 创建应用分页参数的 GORM scope 函数
// 返回在分页时设置 limit 和 offset 的 ScopeFunction
// 分页参数无效时把错误放到 db 上，检查方式和 FindPage 相同。
func (p *Pagination) Scope() ScopeFunction {
	return func(db *gorm.DB) *gorm.DB {
		if err := p.validate(); err != nil {
			db = db.Session(&gorm.Session{}) // The db passed in stays usable // 传进来的 db 不受影响，还能接着用
			_ = db.AddError(err)
			return db
		}
		return db.Limit(p.Limit).Offset(p.Offset)
	}
}

// NewPaginateScope creates a GORM scope function that applies pagination and ordering
// Combines ordering with limit and offset in a single scope, the page goes through the same check as in Pagination.Scope
//
// NewPaginateScope 创建应用分页和排序的 GORM scope 函数
// 在单个 scope 中组合排序、limit 和 offset，分页参数的检查跟 Pagination.Scope 相同
func (repo *BaseRepo[MOD, CLS]) NewPaginateScope(ordering func(cls CLS) gormcnm.Ordering, pagination *Pagination) ScopeFunction {
	return func(db *gorm.DB) *gorm.DB {
		return pagination.Scope()(db.Order(ordering(repo.cls).Ox()))
	}
}
