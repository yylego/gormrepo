//go:build gormcngen_generate || generate

package models

import (
	"reflect"
	"testing"

	"github.com/yylego/gormcngen"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/runpath/runtestpath"
	"gorm.io/gorm"
)

//go:generate go test -run ^TestGenerateModels$ -tags=gormcngen_generate
func TestGenerateModels(t *testing.T) {
	// Get absolute path to target file (models.gen.go)
	absPath := osmustexist.FILE(runtestpath.SrcPath(t))
	t.Log(absPath)

	// Configure generation options, UseTable / UsePlain need TableColumns
	// Nested columns group the ones of gorm.Model as ModelColumns
	options := gormcngen.NewOptions().WithNestedColumns(true)

	// Define models to process
	models := []any{
		&Account{},
		&Example{},
	}

	// Create config and generate
	cfg := gormcngen.NewConfigs(models, options, absPath)
	cfg.WithNestedTypeNames(map[reflect.Type]string{
		reflect.TypeFor[gorm.Model](): "ModelColumns",
	})
	cfg.WithGoBuildDirective(gormcngen.DirectiveSkipGenerate)
	cfg.Gen()
}
