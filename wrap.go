package gormrepo

// The methods in this file turn the repo from one form to the next: GormRepo <-> GormWrap, Modeled, WithContext
// Each one keeps the same db and cls, so the file name wrap means a change of state, not a change of kind
//
// 形态转换方法集中在 wrap.go：GormRepo 与 GormWrap 互转，以及 Modeled、WithContext
// 转换前后用的都是同一份 db 和 cls，所以文件名 wrap 表示的是状态变化，不是类型变化

import "context"

// Gorm converts a GormRepo to a GormWrap, sharing the same DB and CLS instances
// Returns a new GormWrap instance enabling chainable operations
//
// Gorm 将 GormRepo 转换为 GormWrap，共享相同的 DB 和 CLS 实例
// 返回新的 GormWrap 实例以支持链式操作
func (repo *GormRepo[MOD, CLS]) Gorm() *GormWrap[MOD, CLS] {
	return NewGormWrap(repo.db, (*MOD)(nil), repo.cls)
}

// Repo converts a GormWrap to a GormRepo, sharing the same DB and CLS instances
// Returns a new GormRepo instance enabling chainable operations
//
// Repo 将 GormWrap 转换为 GormRepo，共享相同的 DB 和 CLS 实例
// 返回新的 GormRepo 实例以支持链式操作
func (wrap *GormWrap[MOD, CLS]) Repo() *GormRepo[MOD, CLS] {
	return NewGormRepo(wrap.db, (*MOD)(nil), wrap.cls)
}

// Modeled returns a new GormRepo that has db.Model(new(MOD)) applied
// It takes no param since the repo knows its MOD, and pairs with Unscoped as a state of the repo
// The *gorm.DB from Modeled().Where also works as a nested SELECT inside IN (?)
//
// Modeled 返回一个设好 MOD 作为 GORM 模型的新 GormRepo，等同于 db.Model(new(MOD))
// repo 已经知道自己的 MOD，所以不用传参数；它跟 Unscoped 一样表示 repo 的一种状态
// Modeled().Where 拿到的 *gorm.DB 也能当子查询放进 IN (?)
func (repo *GormRepo[MOD, CLS]) Modeled() *GormRepo[MOD, CLS] {
	// Each Model handed to GORM in this package is new(MOD) and not (*MOD)(nil), since GORM uses the Model as a value in two spots:
	//   - With no Dest, as in a nested SELECT inside IN (?) and in Rows() (which Scan calls), GORM takes the Model as the Dest;
	//     (*MOD)(nil) there gives ErrInvalidValue, and the nested SELECT comes out as IN () with nothing inside
	//   - Update and Updates run the update hooks (BeforeSave, BeforeUpdate, AfterUpdate, AfterSave) on the Model;
	//     with (*MOD)(nil) GORM panics inside reflect when MOD defines one of them
	// new(MOD) costs one allocation and gives the same SQL. The (*MOD)(nil) passed to NewGormRepo stays as it is:
	// that param just tells Go which MOD to use, and GORM does not see it.
	//
	// 这个包交给 GORM 的 Model 一律是 new(MOD)，不用 (*MOD)(nil)，因为 GORM 在两处会把 Model 当成值来用：
	//   - 没有 Dest 时（放进 IN (?) 的子查询、Scan 内部调用的 Rows()），GORM 拿 Model 当 Dest；空指针在那里报 ErrInvalidValue，子查询会变成空的 IN ()
	//   - Update、Updates 会在 Model 上执行更新钩子（BeforeSave、BeforeUpdate、AfterUpdate、AfterSave）；MOD 定义了其中任何一个，空指针都会让 GORM 在反射里 panic
	// new(MOD) 只多一次内存分配，生成的 SQL 相同。传给 NewGormRepo 的 (*MOD)(nil) 照旧：那个参数只用来让编译器推断 MOD，GORM 拿不到它
	return NewGormRepo(repo.db.Model(new(MOD)), (*MOD)(nil), repo.cls)
}

// Modeled returns a new GormWrap that has db.Model(new(MOD)) applied
// It takes no param since the wrap knows its MOD, and pairs with Unscoped as a state of the wrap
// The *gorm.DB from Modeled().Where also works as a nested SELECT inside IN (?)
//
// Modeled 返回一个设好 MOD 作为 GORM 模型的新 GormWrap，等同于 db.Model(new(MOD))
// wrap 已经知道自己的 MOD，所以不用传参数；它跟 Unscoped 一样表示 wrap 的一种状态
// Modeled().Where 拿到的 *gorm.DB 也能当子查询放进 IN (?)
func (wrap *GormWrap[MOD, CLS]) Modeled() *GormWrap[MOD, CLS] {
	// 用 new(MOD) 而不用 (*MOD)(nil) 的缘由见 GormRepo 的 Modeled 函数体
	return NewGormWrap(wrap.db.Model(new(MOD)), (*MOD)(nil), wrap.cls)
}

// WithContext sets the context on the GormRepo DB instance
// Returns a new GormRepo instance enabling chainable operations
//
// WithContext 在 GormRepo 的 DB 实例上设置上下文
// 返回新的 GormRepo 实例以支持链式操作
func (repo *GormRepo[MOD, CLS]) WithContext(ctx context.Context) *GormRepo[MOD, CLS] {
	return NewGormRepo(repo.db.WithContext(ctx), (*MOD)(nil), repo.cls)
}

// WithContext sets the context on the GormWrap DB instance
// Returns a new GormWrap instance enabling chainable operations
//
// WithContext 在 GormWrap 的 DB 实例上设置上下文
// 返回新的 GormWrap 实例以支持链式操作
func (wrap *GormWrap[MOD, CLS]) WithContext(ctx context.Context) *GormWrap[MOD, CLS] {
	return NewGormWrap(wrap.db.WithContext(ctx), (*MOD)(nil), wrap.cls)
}
