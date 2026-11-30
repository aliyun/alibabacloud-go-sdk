// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFunction interface {
	dara.Model
	String() string
	GoString() string
	SetClassName(v string) *Function
	GetClassName() *string
	SetDescription(v string) *Function
	GetDescription() *string
	SetFunctionLanguage(v string) *Function
	GetFunctionLanguage() *string
	SetFunctionType(v string) *Function
	GetFunctionType() *string
	SetGmtModified(v int64) *Function
	GetGmtModified() *int64
	SetName(v string) *Function
	GetName() *string
}

type Function struct {
	// The name of the function implementation class.
	//
	// This parameter is required.
	//
	// example:
	//
	// com.example.flink.MyFunction
	ClassName *string `json:"className,omitempty" xml:"className,omitempty"`
	// The description of the function.
	//
	// example:
	//
	// Custom function description
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// FUNCTION_LANGUAGE_INVALID: <code>FUNCTION_LANGUAGE_INVALID = 0;</code>, FUNCTION_LANGUAGE_JAVA: <code>FUNCTION_LANGUAGE_JAVA = 1;</code>, FUNCTION_LANGUAGE_SCALA: <code>FUNCTION_LANGUAGE_SCALA = 2;</code>, FUNCTION_LANGUAGE_PYTHON: <code>FUNCTION_LANGUAGE_PYTHON = 3;</code>
	//
	// This parameter is required.
	//
	// example:
	//
	// FUNCTION_LANGUAGE_JAVA
	FunctionLanguage *string `json:"functionLanguage,omitempty" xml:"functionLanguage,omitempty"`
	// FUNCTION_TYPE_INVALID: <code>FUNCTION_TYPE_INVALID = 0;</code>, FUNCTION_TYPE_FLINK: <code>FUNCTION_TYPE_FLINK = 1;</code>, FUNCTION_TYPE_UNKNOWN_EXTERNAL: <code>FUNCTION_TYPE_UNKNOWN_EXTERNAL = 2;</code>
	//
	// This parameter is required.
	//
	// example:
	//
	// FUNCTION_TYPE_FLINK
	FunctionType *string `json:"functionType,omitempty" xml:"functionType,omitempty"`
	// The timestamp of the last modification of the function.
	//
	// example:
	//
	// 1794225600000
	GmtModified *int64 `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// The name of the function.
	//
	// This parameter is required.
	//
	// example:
	//
	// myFunction
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s Function) String() string {
	return dara.Prettify(s)
}

func (s Function) GoString() string {
	return s.String()
}

func (s *Function) GetClassName() *string {
	return s.ClassName
}

func (s *Function) GetDescription() *string {
	return s.Description
}

func (s *Function) GetFunctionLanguage() *string {
	return s.FunctionLanguage
}

func (s *Function) GetFunctionType() *string {
	return s.FunctionType
}

func (s *Function) GetGmtModified() *int64 {
	return s.GmtModified
}

func (s *Function) GetName() *string {
	return s.Name
}

func (s *Function) SetClassName(v string) *Function {
	s.ClassName = &v
	return s
}

func (s *Function) SetDescription(v string) *Function {
	s.Description = &v
	return s
}

func (s *Function) SetFunctionLanguage(v string) *Function {
	s.FunctionLanguage = &v
	return s
}

func (s *Function) SetFunctionType(v string) *Function {
	s.FunctionType = &v
	return s
}

func (s *Function) SetGmtModified(v int64) *Function {
	s.GmtModified = &v
	return s
}

func (s *Function) SetName(v string) *Function {
	s.Name = &v
	return s
}

func (s *Function) Validate() error {
	return dara.Validate(s)
}
