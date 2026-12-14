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
	// The actual maximum number of records returned per page for this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The list of mission summaries.
	Missions []*ListMissionsResponseBodyMissions `json:"missions,omitempty" xml:"missions,omitempty" type:"Repeated"`
	// The pagination cursor token for the next page. This field is empty if no more results are available.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of missions that meet the filter criteria.
	//
	// example:
	//
	// 12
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
	// The identifier of the Alibaba Cloud service that hosts the mission. This field is read-only and is empty for regular missions.
	//
	// example:
	//
	// apm
	CloudProduct *string `json:"cloudProduct,omitempty" xml:"cloudProduct,omitempty"`
	// The time when the mission was created. The time is in the ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ).
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The name of the associated digital employee.
	//
	// example:
	//
	// ops-bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The display name of the mission.
	//
	// example:
	//
	// Daily inspection task
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether the mission is enabled overall.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The mission name. The name can contain lowercase letters, digits, hyphens (-), and underscores (_). It must start with a lowercase letter or a digit and can be up to 64 characters in length.
	//
	// example:
	//
	// daily-ops-mission
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The notification policy configuration for the mission, including the event routing region, workspace, and human-in-the-loop (HIL) notification channels.
	NotificationPolicy *ListMissionsResponseBodyMissionsNotificationPolicy `json:"notificationPolicy,omitempty" xml:"notificationPolicy,omitempty" type:"Struct"`
	// The time when the mission was last updated. The time is in the ISO 8601 UTC format (YYYY-MM-DDTHH:mm:ssZ).
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mmZ
	//
	// example:
	//
	// 2026-06-01T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The custom variables at the mission level. The variables are key-value pairs in a JSON object, where the values are strings.
	//
	// example:
	//
	// {"workspace":"default-workspace","region":"cn-hangzhou"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s ListMissionsResponseBodyMissions) String() string {
	return dara.Prettify(s)
}

func (s ListMissionsResponseBodyMissions) GoString() string {
	return s.String()
}

func (s *ListMissionsResponseBodyMissions) GetCloudProduct() *string {
	return s.CloudProduct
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

func (s *ListMissionsResponseBodyMissions) SetCloudProduct(v string) *ListMissionsResponseBodyMissions {
	s.CloudProduct = &v
	return s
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
	// The mapping of human-in-the-loop (HIL) interactive card receiving targets, grouped by IM platform identifier. The identifiers are in lowercase and support dingtalk, feishu, lark, wecom, slack, and msteams.
	HilChannels map[string][]*MissionConnectorTarget `json:"hilChannels,omitempty" xml:"hilChannels,omitempty"`
	// The ID of the region associated with the notification policy. It must be specified together with the workspace.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The name of the observability workspace associated with the notification policy. It must be specified together with the region.
	//
	// example:
	//
	// default-workspace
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
