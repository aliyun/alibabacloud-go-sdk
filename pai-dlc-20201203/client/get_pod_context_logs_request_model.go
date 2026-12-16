// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodContextLogsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackLines(v int32) *GetPodContextLogsRequest
	GetBackLines() *int32
	SetForwardLines(v int32) *GetPodContextLogsRequest
	GetForwardLines() *int32
	SetId(v string) *GetPodContextLogsRequest
	GetId() *string
	SetIgnoreTruncate(v bool) *GetPodContextLogsRequest
	GetIgnoreTruncate() *bool
	SetToken(v string) *GetPodContextLogsRequest
	GetToken() *string
}

type GetPodContextLogsRequest struct {
	// The number of preceding log entries to retrieve. Default value: 25. The value must be in the range of [0, 100).
	//
	// example:
	//
	// 25
	BackLines *int32 `json:"BackLines,omitempty" xml:"BackLines,omitempty"`
	// The number of subsequent log entries to retrieve. Default value: 100. The value must be in the range of [0, 100).
	//
	// example:
	//
	// 25
	ForwardLines *int32 `json:"ForwardLines,omitempty" xml:"ForwardLines,omitempty"`
	// The ID of the log entry.
	//
	// example:
	//
	// 4|xxxxxx|x|x%xxxxxx-x
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The parameter used to determine whether to truncate logs. If IgnoreTruncate is set to false, single log entries longer than a certain threshold in the returned logs are truncated. If IgnoreTruncate is set to true, none of the returned logs are truncated, but the logs may be returned early.
	IgnoreTruncate *bool `json:"IgnoreTruncate,omitempty" xml:"IgnoreTruncate,omitempty"`
	// The temporary token used for authentication.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9*****
	Token *string `json:"Token,omitempty" xml:"Token,omitempty"`
}

func (s GetPodContextLogsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPodContextLogsRequest) GoString() string {
	return s.String()
}

func (s *GetPodContextLogsRequest) GetBackLines() *int32 {
	return s.BackLines
}

func (s *GetPodContextLogsRequest) GetForwardLines() *int32 {
	return s.ForwardLines
}

func (s *GetPodContextLogsRequest) GetId() *string {
	return s.Id
}

func (s *GetPodContextLogsRequest) GetIgnoreTruncate() *bool {
	return s.IgnoreTruncate
}

func (s *GetPodContextLogsRequest) GetToken() *string {
	return s.Token
}

func (s *GetPodContextLogsRequest) SetBackLines(v int32) *GetPodContextLogsRequest {
	s.BackLines = &v
	return s
}

func (s *GetPodContextLogsRequest) SetForwardLines(v int32) *GetPodContextLogsRequest {
	s.ForwardLines = &v
	return s
}

func (s *GetPodContextLogsRequest) SetId(v string) *GetPodContextLogsRequest {
	s.Id = &v
	return s
}

func (s *GetPodContextLogsRequest) SetIgnoreTruncate(v bool) *GetPodContextLogsRequest {
	s.IgnoreTruncate = &v
	return s
}

func (s *GetPodContextLogsRequest) SetToken(v string) *GetPodContextLogsRequest {
	s.Token = &v
	return s
}

func (s *GetPodContextLogsRequest) Validate() error {
	return dara.Validate(s)
}
