package script

import (
	"fmt"

	"github.com/Galdoba/edts/internal/transcode"
	"github.com/Galdoba/edts/internal/transcode/product"
)

type ScriptWriter struct {
	Project *transcode.Project
	// TargetSchema  schema.ProductSchema
	Scripts map[int]string
	request *product.ProductRequest
	// requestSchema schema.ProductSchema
	streamMap map[string]product.SourceInfo
}

func New(prj *transcode.Project) *ScriptWriter {
	sw := ScriptWriter{}
	sw.Project = prj
	sw.Scripts = make(map[int]string)
	// sw.requestSchema = schema.Undefined
	return &sw
}

func (sw *ScriptWriter) Generate(i int) error {
	if len(sw.Project.TargetProducts)-1 < i {
		return fmt.Errorf("product %v not requested", i)
	}
	sw.request = sw.Project.TargetProducts[i]
	return nil
}

func (sw *ScriptWriter) guessSchema(i int) error {
	return nil
}
