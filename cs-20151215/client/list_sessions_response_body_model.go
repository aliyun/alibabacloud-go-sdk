// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSessionsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListSessionsResponseBody
	GetNextToken() *string
	SetSessions(v []*ListSessionsResponseBodySessions) *ListSessionsResponseBody
	GetSessions() []*ListSessionsResponseBodySessions
	SetTotalCount(v int32) *ListSessionsResponseBody
	GetTotalCount() *int32
}

type ListSessionsResponseBody struct {
	// The maximum number of sessions to return per page for this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"max_results,omitempty" xml:"max_results,omitempty"`
	// The pagination token for the next page. An empty value indicates that no more pages are available.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ==
	NextToken *string `json:"next_token,omitempty" xml:"next_token,omitempty"`
	// The list of sessions on the current page. An empty array is returned if no matching sessions are found.
	Sessions []*ListSessionsResponseBodySessions `json:"sessions,omitempty" xml:"sessions,omitempty" type:"Repeated"`
	// The total number of sessions that match the filter conditions.
	//
	// example:
	//
	// 32
	TotalCount *int32 `json:"total_count,omitempty" xml:"total_count,omitempty"`
}

func (s ListSessionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSessionsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSessionsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSessionsResponseBody) GetSessions() []*ListSessionsResponseBodySessions {
	return s.Sessions
}

func (s *ListSessionsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListSessionsResponseBody) SetMaxResults(v int32) *ListSessionsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSessionsResponseBody) SetNextToken(v string) *ListSessionsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSessionsResponseBody) SetSessions(v []*ListSessionsResponseBodySessions) *ListSessionsResponseBody {
	s.Sessions = v
	return s
}

func (s *ListSessionsResponseBody) SetTotalCount(v int32) *ListSessionsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListSessionsResponseBody) Validate() error {
	if s.Sessions != nil {
		for _, item := range s.Sessions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSessionsResponseBodySessions struct {
	// The session summary. The content varies based on the session source and may be empty if no summary is generated.
	//
	// example:
	//
	// {"title":"Query cluster status"}
	Abstract map[string]interface{} `json:"abstract,omitempty" xml:"abstract,omitempty"`
	// The ID of the cluster associated with the session. This field may not be returned if the session is not associated with a cluster or if the cluster information cannot be obtained.
	//
	// example:
	//
	// c0123456789abcdef0123456789abcdef
	ClusterId *string `json:"cluster_id,omitempty" xml:"cluster_id,omitempty"`
	// The session context. The specific content varies based on the session scenario.
	//
	// example:
	//
	// {"cluster_id":"c0123456789abcdef0123456789abcdef"}
	Context map[string]interface{} `json:"context,omitempty" xml:"context,omitempty"`
	// The time when the session was created. The time follows the RFC 3339 standard and is displayed in UTC.
	//
	// example:
	//
	// 2026-12-22T08:00:00Z
	CreateTime *string `json:"create_time,omitempty" xml:"create_time,omitempty"`
	// The session mode. agent indicates the agent mode, and chat indicates the conversation mode.
	//
	// example:
	//
	// agent
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The session ID, which is used to identify a session.
	//
	// example:
	//
	// 3ab93bc4c0f842f18f12db2ea11cbfa7
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// The source of the session. For example, user indicates that the session is initiated by a user, and aiops-guard indicates that the session is initiated by AIOps Guard.
	//
	// example:
	//
	// user
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The session title.
	//
	// example:
	//
	// Query cluster status
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// The time when the session was last updated. The time follows the RFC 3339 standard and is displayed in UTC.
	//
	// example:
	//
	// 2026-12-22T08:01:00Z
	UpdateTime *string `json:"update_time,omitempty" xml:"update_time,omitempty"`
}

func (s ListSessionsResponseBodySessions) String() string {
	return dara.Prettify(s)
}

func (s ListSessionsResponseBodySessions) GoString() string {
	return s.String()
}

func (s *ListSessionsResponseBodySessions) GetAbstract() map[string]interface{} {
	return s.Abstract
}

func (s *ListSessionsResponseBodySessions) GetClusterId() *string {
	return s.ClusterId
}

func (s *ListSessionsResponseBodySessions) GetContext() map[string]interface{} {
	return s.Context
}

func (s *ListSessionsResponseBodySessions) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListSessionsResponseBodySessions) GetMode() *string {
	return s.Mode
}

func (s *ListSessionsResponseBodySessions) GetSessionId() *string {
	return s.SessionId
}

func (s *ListSessionsResponseBodySessions) GetSource() *string {
	return s.Source
}

func (s *ListSessionsResponseBodySessions) GetTitle() *string {
	return s.Title
}

func (s *ListSessionsResponseBodySessions) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListSessionsResponseBodySessions) SetAbstract(v map[string]interface{}) *ListSessionsResponseBodySessions {
	s.Abstract = v
	return s
}

func (s *ListSessionsResponseBodySessions) SetClusterId(v string) *ListSessionsResponseBodySessions {
	s.ClusterId = &v
	return s
}

func (s *ListSessionsResponseBodySessions) SetContext(v map[string]interface{}) *ListSessionsResponseBodySessions {
	s.Context = v
	return s
}

func (s *ListSessionsResponseBodySessions) SetCreateTime(v string) *ListSessionsResponseBodySessions {
	s.CreateTime = &v
	return s
}

func (s *ListSessionsResponseBodySessions) SetMode(v string) *ListSessionsResponseBodySessions {
	s.Mode = &v
	return s
}

func (s *ListSessionsResponseBodySessions) SetSessionId(v string) *ListSessionsResponseBodySessions {
	s.SessionId = &v
	return s
}

func (s *ListSessionsResponseBodySessions) SetSource(v string) *ListSessionsResponseBodySessions {
	s.Source = &v
	return s
}

func (s *ListSessionsResponseBodySessions) SetTitle(v string) *ListSessionsResponseBodySessions {
	s.Title = &v
	return s
}

func (s *ListSessionsResponseBodySessions) SetUpdateTime(v string) *ListSessionsResponseBodySessions {
	s.UpdateTime = &v
	return s
}

func (s *ListSessionsResponseBodySessions) Validate() error {
	return dara.Validate(s)
}
