// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopLatestJobHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *StopLatestJobHeaders
	GetCommonHeaders() map[string]*string
	SetWorkspace(v string) *StopLatestJobHeaders
	GetWorkspace() *string
}

type StopLatestJobHeaders struct {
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

func (s StopLatestJobHeaders) String() string {
	return dara.Prettify(s)
}

func (s StopLatestJobHeaders) GoString() string {
	return s.String()
}

func (s *StopLatestJobHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *StopLatestJobHeaders) GetWorkspace() *string {
	return s.Workspace
}

func (s *StopLatestJobHeaders) SetCommonHeaders(v map[string]*string) *StopLatestJobHeaders {
	s.CommonHeaders = v
	return s
}

func (s *StopLatestJobHeaders) SetWorkspace(v string) *StopLatestJobHeaders {
	s.Workspace = &v
	return s
}

func (s *StopLatestJobHeaders) Validate() error {
	return dara.Validate(s)
}
