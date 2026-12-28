// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMissionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMissionsResponseBody
	GetMaxResults() *int32
	SetMissions(v []*ListMissionsResponseBodyMissions) *ListMissionsResponseBody
	GetMissions() []*ListMissionsResponseBodyMissions
	SetNextToken(v string) *ListMissionsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMissionsResponseBody
	GetRequestId() *string
	SetTotal(v int32) *ListMissionsResponseBody
	GetTotal() *int32
}

type ListMissionsResponseBody struct {
	// The maximum number of items returned per page in this query.
	//
	// example:
	//
	// 1
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The list of missions returned on the current page.
	Missions []*ListMissionsResponseBodyMissions `json:"missions,omitempty" xml:"missions,omitempty" type:"Repeated"`
	// The pagination cursor for the next page. If more results are available, pass this value as the nextToken parameter in the next request. If no more results are available, an empty string is returned.
	//
	// example:
	//
	// pY4F9_xA2-Vw1Q6R3s0nBA
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The ID of the request. You can use the ID to locate and troubleshoot call issues.
	//
	// example:
	//
	// 7C3E1A5B-68E0-4D6C-92BB-8C7D6A1E5D20
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of missions that meet the filter conditions and are visible to the caller, including all pages.
	//
	// example:
	//
	// 3
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListMissionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMissionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListMissionsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMissionsResponseBody) GetMissions() []*ListMissionsResponseBodyMissions {
	return s.Missions
}

func (s *ListMissionsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMissionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMissionsResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *ListMissionsResponseBody) SetMaxResults(v int32) *ListMissionsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMissionsResponseBody) SetMissions(v []*ListMissionsResponseBodyMissions) *ListMissionsResponseBody {
	s.Missions = v
	return s
}

func (s *ListMissionsResponseBody) SetNextToken(v string) *ListMissionsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMissionsResponseBody) SetRequestId(v string) *ListMissionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMissionsResponseBody) SetTotal(v int32) *ListMissionsResponseBody {
	s.Total = &v
	return s
}

func (s *ListMissionsResponseBody) Validate() error {
	if s.Missions != nil {
		for _, item := range s.Missions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMissionsResponseBodyMissions struct {
	// The time when the mission was created. The time is in the ISO 8601 format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2024-01-01T00:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the digital employee associated with the mission.
	//
	// example:
	//
	// custom-emp
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the mission.
	//
	// example:
	//
	// Routine inspection task
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Indicates whether the mission is enabled. A value of true indicates that the mission is enabled. A value of false indicates that the mission is disabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The resource name of the mission.
	//
	// example:
	//
	// plain-mission
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The notification policy of the mission, which includes the region, workspace, and human-in-the-loop (HIL) instant messaging notification channels.
	NotificationPolicy *ListMissionsResponseBodyMissionsNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The time when the mission was last updated. The time is in the ISO 8601 format.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2024-01-02T00:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The runtime variables of the mission, returned as an object consisting of variable names and string values.
	//
	// example:
	//
	// {"workspace":"ops-demo"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s ListMissionsResponseBodyMissions) String() string {
	return dara.Prettify(s)
}

func (s ListMissionsResponseBodyMissions) GoString() string {
	return s.String()
}

func (s *ListMissionsResponseBodyMissions) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListMissionsResponseBodyMissions) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *ListMissionsResponseBodyMissions) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListMissionsResponseBodyMissions) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMissionsResponseBodyMissions) GetName() *string {
	return s.Name
}

func (s *ListMissionsResponseBodyMissions) GetNotificationPolicy() *ListMissionsResponseBodyMissionsNotificationPolicy {
	return s.NotificationPolicy
}

func (s *ListMissionsResponseBodyMissions) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListMissionsResponseBodyMissions) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *ListMissionsResponseBodyMissions) SetCreateTime(v string) *ListMissionsResponseBodyMissions {
	s.CreateTime = &v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetDigitalEmployeeName(v string) *ListMissionsResponseBodyMissions {
	s.DigitalEmployeeName = &v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetDisplayName(v string) *ListMissionsResponseBodyMissions {
	s.DisplayName = &v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetEnabled(v bool) *ListMissionsResponseBodyMissions {
	s.Enabled = &v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetName(v string) *ListMissionsResponseBodyMissions {
	s.Name = &v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetNotificationPolicy(v *ListMissionsResponseBodyMissionsNotificationPolicy) *ListMissionsResponseBodyMissions {
	s.NotificationPolicy = v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetUpdateTime(v string) *ListMissionsResponseBodyMissions {
	s.UpdateTime = &v
	return s
}

func (s *ListMissionsResponseBodyMissions) SetVariables(v map[string]interface{}) *ListMissionsResponseBodyMissions {
	s.Variables = v
	return s
}

func (s *ListMissionsResponseBodyMissions) Validate() error {
	if s.NotificationPolicy != nil {
		if err := s.NotificationPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMissionsResponseBodyMissionsNotificationPolicy struct {
	// The HIL IM notification channels.
	//
	// example:
	//
	// {"slack":[{"id":"C0123456789","displayName":"Inspection notification group","targetType":"group"}]}
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The ID of the region used by the notification policy. An empty string is returned if it is not configured.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the workspace used by the notification policy. An empty string is returned if it is not configured.
	//
	// example:
	//
	// ops-demo
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListMissionsResponseBodyMissionsNotificationPolicy) String() string {
	return dara.Prettify(s)
}

func (s ListMissionsResponseBodyMissionsNotificationPolicy) GoString() string {
	return s.String()
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) GetHilChannels() map[string][]*MissionConnectorTarget {
	return s.HilChannels
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) GetRegion() *string {
	return s.Region
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) SetHilChannels(v map[string][]*MissionConnectorTarget) *ListMissionsResponseBodyMissionsNotificationPolicy {
	s.HilChannels = v
	return s
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) SetRegion(v string) *ListMissionsResponseBodyMissionsNotificationPolicy {
	s.Region = &v
	return s
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) SetWorkspace(v string) *ListMissionsResponseBodyMissionsNotificationPolicy {
	s.Workspace = &v
	return s
}

func (s *ListMissionsResponseBodyMissionsNotificationPolicy) Validate() error {
	return dara.Validate(s)
}
