// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAbstract(v map[string]interface{}) *DescribeSessionResponseBody
	GetAbstract() map[string]interface{}
	SetContext(v map[string]interface{}) *DescribeSessionResponseBody
	GetContext() map[string]interface{}
	SetCreateTime(v string) *DescribeSessionResponseBody
	GetCreateTime() *string
	SetMode(v string) *DescribeSessionResponseBody
	GetMode() *string
	SetSessionId(v string) *DescribeSessionResponseBody
	GetSessionId() *string
	SetSource(v string) *DescribeSessionResponseBody
	GetSource() *string
	SetTitle(v string) *DescribeSessionResponseBody
	GetTitle() *string
	SetUpdateTime(v string) *DescribeSessionResponseBody
	GetUpdateTime() *string
}

type DescribeSessionResponseBody struct {
	// The session summary. The content varies depending on the session source and may be empty if no summary is generated.
	//
	// example:
	//
	// {"title":"Query cluster status"}
	Abstract map[string]interface{} `json:"abstract,omitempty" xml:"abstract,omitempty"`
	// The context provided when the session is created, such as the cluster ID. The specific fields depend on the session scenario and may be empty if not provided.
	//
	// example:
	//
	// {"cluster_id":"c0123456789abcdef0123456789abcdef"}
	Context map[string]interface{} `json:"context,omitempty" xml:"context,omitempty"`
	// The time when the session was created, in RFC 3339 format and UTC time zone.
	//
	// example:
	//
	// 2026-04-22T05:56:09Z
	CreateTime *string `json:"create_time,omitempty" xml:"create_time,omitempty"`
	// The session mode. agent indicates agent mode, and chat indicates conversation mode.
	//
	// example:
	//
	// agent
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The session ID, which is the same as the SessionID in the request.
	//
	// example:
	//
	// 3ab93bc4c0f842f18f12db2ea11cbfa7
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// The session source, which may be empty. To confirm the source, call ListSessions and check the source field of the corresponding session.
	//
	// example:
	//
	// user
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The session title.
	//
	// example:
	//
	// "Help me diagnose the cluster"
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the session was last updated, in RFC 3339 format and UTC time zone.
	//
	// example:
	//
	// 2026-04-22T05:56:09Z
	UpdateTime *string `json:"update_time,omitempty" xml:"update_time,omitempty"`
}

func (s DescribeSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSessionResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSessionResponseBody) GetAbstract() map[string]interface{} {
	return s.Abstract
}

func (s *DescribeSessionResponseBody) GetContext() map[string]interface{} {
	return s.Context
}

func (s *DescribeSessionResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeSessionResponseBody) GetMode() *string {
	return s.Mode
}

func (s *DescribeSessionResponseBody) GetSessionId() *string {
	return s.SessionId
}

func (s *DescribeSessionResponseBody) GetSource() *string {
	return s.Source
}

func (s *DescribeSessionResponseBody) GetTitle() *string {
	return s.Title
}

func (s *DescribeSessionResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *DescribeSessionResponseBody) SetAbstract(v map[string]interface{}) *DescribeSessionResponseBody {
	s.Abstract = v
	return s
}

func (s *DescribeSessionResponseBody) SetContext(v map[string]interface{}) *DescribeSessionResponseBody {
	s.Context = v
	return s
}

func (s *DescribeSessionResponseBody) SetCreateTime(v string) *DescribeSessionResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeSessionResponseBody) SetMode(v string) *DescribeSessionResponseBody {
	s.Mode = &v
	return s
}

func (s *DescribeSessionResponseBody) SetSessionId(v string) *DescribeSessionResponseBody {
	s.SessionId = &v
	return s
}

func (s *DescribeSessionResponseBody) SetSource(v string) *DescribeSessionResponseBody {
	s.Source = &v
	return s
}

func (s *DescribeSessionResponseBody) SetTitle(v string) *DescribeSessionResponseBody {
	s.Title = &v
	return s
}

func (s *DescribeSessionResponseBody) SetUpdateTime(v string) *DescribeSessionResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *DescribeSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
