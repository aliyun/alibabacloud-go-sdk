// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRegisterUdfFunctionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClassName(v string) *RegisterUdfFunctionRequest
	GetClassName() *string
	SetFunctionName(v string) *RegisterUdfFunctionRequest
	GetFunctionName() *string
	SetUdfArtifactName(v string) *RegisterUdfFunctionRequest
	GetUdfArtifactName() *string
}

type RegisterUdfFunctionRequest struct {
	// The class name corresponding to the user-defined function.
	//
	// This parameter is required.
	//
	// example:
	//
	// orderRank
	ClassName *string `json:"className,omitempty" xml:"className,omitempty"`
	// The function name. It is generally the same as the class name, but you can specify a custom name.
	//
	// This parameter is required.
	//
	// example:
	//
	// orderRank
	FunctionName *string `json:"functionName,omitempty" xml:"functionName,omitempty"`
	// The name of the JAR or Python file corresponding to the user-defined function.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-udf
	UdfArtifactName *string `json:"udfArtifactName,omitempty" xml:"udfArtifactName,omitempty"`
}

func (s RegisterUdfFunctionRequest) String() string {
	return dara.Prettify(s)
}

func (s RegisterUdfFunctionRequest) GoString() string {
	return s.String()
}

func (s *RegisterUdfFunctionRequest) GetClassName() *string {
	return s.ClassName
}

func (s *RegisterUdfFunctionRequest) GetFunctionName() *string {
	return s.FunctionName
}

func (s *RegisterUdfFunctionRequest) GetUdfArtifactName() *string {
	return s.UdfArtifactName
}

func (s *RegisterUdfFunctionRequest) SetClassName(v string) *RegisterUdfFunctionRequest {
	s.ClassName = &v
	return s
}

func (s *RegisterUdfFunctionRequest) SetFunctionName(v string) *RegisterUdfFunctionRequest {
	s.FunctionName = &v
	return s
}

func (s *RegisterUdfFunctionRequest) SetUdfArtifactName(v string) *RegisterUdfFunctionRequest {
	s.UdfArtifactName = &v
	return s
}

func (s *RegisterUdfFunctionRequest) Validate() error {
	return dara.Validate(s)
}
