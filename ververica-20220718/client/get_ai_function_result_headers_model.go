// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiFunctionResultHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetAiFunctionResultHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetAiFunctionResultHeaders
	GetWorkspace() *string
}

type GetAiFunctionResultHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// This parameter is required.
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetAiFunctionResultHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetAiFunctionResultHeaders) GoString() string {
	return s.String()
}

func (s *GetAiFunctionResultHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetAiFunctionResultHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetAiFunctionResultHeaders) SetCommonHeaders(v map[string]*string) *GetAiFunctionResultHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetAiFunctionResultHeaders) SetWorkspace(v string) *GetAiFunctionResultHeaders {
	s.Workspace = &v
	return s
}

func (s *GetAiFunctionResultHeaders) Validate() error {
	return dara.Validate(s)
}
