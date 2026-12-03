// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeAiFunctionAsyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFunctionVersion(v string) *InvokeAiFunctionAsyncRequest
	GetFunctionVersion() *string
	SetInputs(v map[string]*string) *InvokeAiFunctionAsyncRequest
	GetInputs() map[string]*string
}

type InvokeAiFunctionAsyncRequest struct {
	// This parameter is required.
	FunctionVersion *string `json:"functionVersion,omitempty" xml:"functionVersion,omitempty"`
	// This parameter is required.
	Inputs map[string]*string `json:"inputs,omitempty" xml:"inputs,omitempty"`
}

func (s InvokeAiFunctionAsyncRequest) String() string {
	return dara.Prettify(s)
}

func (s InvokeAiFunctionAsyncRequest) GoString() string {
	return s.String()
}

func (s *InvokeAiFunctionAsyncRequest) GetFunctionVersion() *string {
	return s.FunctionVersion
}

func (s *InvokeAiFunctionAsyncRequest) GetInputs() map[string]*string {
	return s.Inputs
}

func (s *InvokeAiFunctionAsyncRequest) SetFunctionVersion(v string) *InvokeAiFunctionAsyncRequest {
	s.FunctionVersion = &v
	return s
}

func (s *InvokeAiFunctionAsyncRequest) SetInputs(v map[string]*string) *InvokeAiFunctionAsyncRequest {
	s.Inputs = v
	return s
}

func (s *InvokeAiFunctionAsyncRequest) Validate() error {
	return dara.Validate(s)
}
