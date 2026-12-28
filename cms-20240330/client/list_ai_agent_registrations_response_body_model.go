// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiAgentRegistrationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentList(v []*ListAiAgentRegistrationsResponseBodyAgentList) *ListAiAgentRegistrationsResponseBody
	GetAgentList() []*ListAiAgentRegistrationsResponseBodyAgentList
	SetMaxResults(v int32) *ListAiAgentRegistrationsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAiAgentRegistrationsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAiAgentRegistrationsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListAiAgentRegistrationsResponseBody
	GetTotalCount() *int32
}

type ListAiAgentRegistrationsResponseBody struct {
	// The list of enabled AI agent registration records returned on the current page.
	AgentList []*ListAiAgentRegistrationsResponseBodyAgentList `json:"agentList,omitempty" xml:"agentList,omitempty" type:"Repeated"`
	// The actual maximum number of records returned per page used by the server.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to query the next page. If a non-empty value is returned, pass it as is to the `nextToken` parameter in the next request. An empty string indicates that no more pages are available.
	//
	// example:
	//
	// c3lzOjIw
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12A3B456-78CD-490E-90A1-00000000B002
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of registration records that meet the query conditions, returned in the first query. Subsequent pages return `-1`. You can use the total count returned on the first page.
	//
	// example:
	//
	// 21
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListAiAgentRegistrationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAiAgentRegistrationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAiAgentRegistrationsResponseBody) GetAgentList() []*ListAiAgentRegistrationsResponseBodyAgentList {
	return s.AgentList
}

func (s *ListAiAgentRegistrationsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAiAgentRegistrationsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAiAgentRegistrationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAiAgentRegistrationsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListAiAgentRegistrationsResponseBody) SetAgentList(v []*ListAiAgentRegistrationsResponseBodyAgentList) *ListAiAgentRegistrationsResponseBody {
	s.AgentList = v
	return s
}

func (s *ListAiAgentRegistrationsResponseBody) SetMaxResults(v int32) *ListAiAgentRegistrationsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBody) SetNextToken(v string) *ListAiAgentRegistrationsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBody) SetRequestId(v string) *ListAiAgentRegistrationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBody) SetTotalCount(v int32) *ListAiAgentRegistrationsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBody) Validate() error {
	if s.AgentList != nil {
		for _, item := range s.AgentList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAiAgentRegistrationsResponseBodyAgentList struct {
	// The main feature description of the AI agent.
	//
	// example:
	//
	// Automatically performs root cause analysis on alerts, generates analysis reports, and sends notifications
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The English feature description of the AI agent.
	//
	// example:
	//
	// Automatically performs root cause analysis on alerts, generates reports, and notifies.
	DescriptionEn *string `json:"descriptionEn,omitempty" xml:"descriptionEn,omitempty"`
	// The primary display name of the AI agent.
	//
	// example:
	//
	// Intelligent Root Cause Analysis Agent
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The English display name of the AI agent.
	//
	// example:
	//
	// RCA Agent
	NameEn *string `json:"nameEn,omitempty" xml:"nameEn,omitempty"`
	// The maximum rate for delivering events to the AI agent, in events per minute.
	//
	// example:
	//
	// 5000
	RateLimitPerMin *int32 `json:"rateLimitPerMin,omitempty" xml:"rateLimitPerMin,omitempty"`
	// The source of the AI agent registration record. `SYSTEM` indicates a system-level registration.
	//
	// example:
	//
	// SYSTEM
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The registration status of the AI agent. `ACTIVE` indicates that the AI agent is enabled.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The unique identifier of the AI agent.
	//
	// example:
	//
	// agent-rca-001
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s ListAiAgentRegistrationsResponseBodyAgentList) String() string {
	return dara.Prettify(s)
}

func (s ListAiAgentRegistrationsResponseBodyAgentList) GoString() string {
	return s.String()
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetDescription() *string {
	return s.Description
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetDescriptionEn() *string {
	return s.DescriptionEn
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetName() *string {
	return s.Name
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetNameEn() *string {
	return s.NameEn
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetRateLimitPerMin() *int32 {
	return s.RateLimitPerMin
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetSource() *string {
	return s.Source
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetStatus() *string {
	return s.Status
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) GetUuid() *string {
	return s.Uuid
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetDescription(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.Description = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetDescriptionEn(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.DescriptionEn = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetName(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.Name = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetNameEn(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.NameEn = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetRateLimitPerMin(v int32) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.RateLimitPerMin = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetSource(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.Source = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetStatus(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.Status = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) SetUuid(v string) *ListAiAgentRegistrationsResponseBodyAgentList {
	s.Uuid = &v
	return s
}

func (s *ListAiAgentRegistrationsResponseBodyAgentList) Validate() error {
	return dara.Validate(s)
}
