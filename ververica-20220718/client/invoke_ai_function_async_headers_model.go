// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInvokeAiFunctionAsyncHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *InvokeAiFunctionAsyncHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *InvokeAiFunctionAsyncHeaders
	GetWorkspace() *string
}

type InvokeAiFunctionAsyncHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// This parameter is required.
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s InvokeAiFunctionAsyncHeaders) String() string {
	return dara.Prettify(s)
}

func (s InvokeAiFunctionAsyncHeaders) GoString() string {
	return s.String()
}

func (s *InvokeAiFunctionAsyncHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *InvokeAiFunctionAsyncHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *InvokeAiFunctionAsyncHeaders) SetCommonHeaders(v map[string]*string) *InvokeAiFunctionAsyncHeaders {
	s.CommonHeaders = v
	return s
}

func (s *InvokeAiFunctionAsyncHeaders) SetWorkspace(v string) *InvokeAiFunctionAsyncHeaders {
	s.Workspace = &v
	return s
}

func (s *InvokeAiFunctionAsyncHeaders) Validate() error {
	return dara.Validate(s)
}
