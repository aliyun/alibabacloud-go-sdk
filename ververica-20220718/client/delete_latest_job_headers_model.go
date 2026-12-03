// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLatestJobHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *DeleteLatestJobHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *DeleteLatestJobHeaders
	GetWorkspace() *string
}

type DeleteLatestJobHeaders struct {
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

func (s DeleteLatestJobHeaders) String() string {
	return dara.Prettify(s)
}

func (s DeleteLatestJobHeaders) GoString() string {
	return s.String()
}

func (s *DeleteLatestJobHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *DeleteLatestJobHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteLatestJobHeaders) SetCommonHeaders(v map[string]*string) *DeleteLatestJobHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteLatestJobHeaders) SetWorkspace(v string) *DeleteLatestJobHeaders {
	s.Workspace = &v
	return s
}

func (s *DeleteLatestJobHeaders) Validate() error {
	return dara.Validate(s)
}
