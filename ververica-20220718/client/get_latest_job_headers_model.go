// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLatestJobHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *GetLatestJobHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *GetLatestJobHeaders
	GetWorkspace() *string
}

type GetLatestJobHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The workspace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// a14bd5d90a****
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetLatestJobHeaders) String() string {
	return dara.Prettify(s)
}

func (s GetLatestJobHeaders) GoString() string {
	return s.String()
}

func (s *GetLatestJobHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *GetLatestJobHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetLatestJobHeaders) SetCommonHeaders(v map[string]*string) *GetLatestJobHeaders {
	s.CommonHeaders = v
	return s
}

func (s *GetLatestJobHeaders) SetWorkspace(v string) *GetLatestJobHeaders {
	s.Workspace = &v
	return s
}

func (s *GetLatestJobHeaders) Validate() error {
	return dara.Validate(s)
}
