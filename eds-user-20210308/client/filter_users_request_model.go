// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFilterUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *FilterUsersRequest
	GetBusinessChannel() *string
	SetExcludeEndUserIds(v []*string) *FilterUsersRequest
	GetExcludeEndUserIds() []*string
	SetFilter(v string) *FilterUsersRequest
	GetFilter() *string
	SetFilterMap(v map[string]*string) *FilterUsersRequest
	GetFilterMap() map[string]*string
	SetIncludeDesktopCount(v bool) *FilterUsersRequest
	GetIncludeDesktopCount() *bool
	SetIncludeDesktopGroupCount(v bool) *FilterUsersRequest
	GetIncludeDesktopGroupCount() *bool
	SetIncludeEndUserIds(v []*string) *FilterUsersRequest
	GetIncludeEndUserIds() []*string
	SetIncludeOrgInfo(v bool) *FilterUsersRequest
	GetIncludeOrgInfo() *bool
	SetIncludeSupportIdps(v bool) *FilterUsersRequest
	GetIncludeSupportIdps() *bool
	SetIsQueryAllSubOrgs(v bool) *FilterUsersRequest
	GetIsQueryAllSubOrgs() *bool
	SetMaxResults(v int64) *FilterUsersRequest
	GetMaxResults() *int64
	SetNextToken(v string) *FilterUsersRequest
	GetNextToken() *string
	SetOrderParam(v *FilterUsersRequestOrderParam) *FilterUsersRequest
	GetOrderParam() *FilterUsersRequestOrderParam
	SetOrgId(v string) *FilterUsersRequest
	GetOrgId() *string
	SetOwnerType(v string) *FilterUsersRequest
	GetOwnerType() *string
	SetPropertyFilterParam(v []*FilterUsersRequestPropertyFilterParam) *FilterUsersRequest
	GetPropertyFilterParam() []*FilterUsersRequestPropertyFilterParam
	SetPropertyKeyValueFilterParam(v []*FilterUsersRequestPropertyKeyValueFilterParam) *FilterUsersRequest
	GetPropertyKeyValueFilterParam() []*FilterUsersRequestPropertyKeyValueFilterParam
	SetShowExtras(v map[string]*string) *FilterUsersRequest
	GetShowExtras() map[string]*string
	SetStatus(v int32) *FilterUsersRequest
	GetStatus() *int32
}

type FilterUsersRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of usernames (EndUserIds) to exclude by exact match.
	ExcludeEndUserIds []*string `json:"ExcludeEndUserIds,omitempty" xml:"ExcludeEndUserIds,omitempty" type:"Repeated"`
	// The fuzzy search string. This parameter supports matching the username (EndUserId) and email address (Email). Wildcards (\*) are supported. For example, if you set this parameter to a*m, all results where the username or email address starts with a and ends with m are returned.
	//
	// example:
	//
	// a*m
	Filter *string `json:"Filter,omitempty" xml:"Filter,omitempty"`
	// The mapping of fuzzy match conditions for user information. This parameter supports fields such as username, description, phone number, email address, nickname, and employee ID.
	//
	// example:
	//
	// {"nameFilter":"alice"}
	FilterMap map[string]*string `json:"FilterMap,omitempty" xml:"FilterMap,omitempty"`
	// Specifies whether to return the number of cloud desktops assigned to the user.
	//
	// example:
	//
	// true
	IncludeDesktopCount *bool `json:"IncludeDesktopCount,omitempty" xml:"IncludeDesktopCount,omitempty"`
	// Specifies whether to return the number of cloud desktop pools assigned to the user.
	//
	// example:
	//
	// false
	IncludeDesktopGroupCount *bool `json:"IncludeDesktopGroupCount,omitempty" xml:"IncludeDesktopGroupCount,omitempty"`
	// The list of convenience account usernames to include in the query results.
	IncludeEndUserIds []*string `json:"IncludeEndUserIds,omitempty" xml:"IncludeEndUserIds,omitempty" type:"Repeated"`
	// Specifies whether to include organization information.
	IncludeOrgInfo *bool `json:"IncludeOrgInfo,omitempty" xml:"IncludeOrgInfo,omitempty"`
	// Specifies whether to include the supported logon types.
	IncludeSupportIdps *bool `json:"IncludeSupportIdps,omitempty" xml:"IncludeSupportIdps,omitempty"`
	// Specifies whether to query all sub-organizations.
	IsQueryAllSubOrgs *bool `json:"IsQueryAllSubOrgs,omitempty" xml:"IsQueryAllSubOrgs,omitempty"`
	// The number of entries to return per page. If the value is greater than 100, it is automatically reset to 100.
	//
	// example:
	//
	// 10
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token for the next query. You do not need to specify this parameter for the first call. If the response does not contain all results, the returned NextToken is not empty. You can use the returned NextToken in subsequent queries to retrieve the remaining results.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The supported sorting parameters.
	OrderParam *FilterUsersRequestOrderParam `json:"OrderParam,omitempty" xml:"OrderParam,omitempty" type:"Struct"`
	// The ID of the enterprise organization.
	//
	// example:
	//
	// org-aliyun-wy-org-id
	OrgId *string `json:"OrgId,omitempty" xml:"OrgId,omitempty"`
	// The account activation type.
	//
	// example:
	//
	// Normal
	OwnerType *string `json:"OwnerType,omitempty" xml:"OwnerType,omitempty"`
	// The list of user attributes to use for fuzzy search.
	PropertyFilterParam []*FilterUsersRequestPropertyFilterParam `json:"PropertyFilterParam,omitempty" xml:"PropertyFilterParam,omitempty" type:"Repeated"`
	// The list of attribute names and attribute values.
	PropertyKeyValueFilterParam []*FilterUsersRequestPropertyKeyValueFilterParam `json:"PropertyKeyValueFilterParam,omitempty" xml:"PropertyKeyValueFilterParam,omitempty" type:"Repeated"`
	// The mapping of switches for additional return information. This parameter controls whether to display desktop policy information.
	//
	// example:
	//
	// {"resourcePolicy":"true"}
	ShowExtras map[string]*string `json:"ShowExtras,omitempty" xml:"ShowExtras,omitempty"`
	// The status used to filter users.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s FilterUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s FilterUsersRequest) GoString() string {
	return s.String()
}

func (s *FilterUsersRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *FilterUsersRequest) GetExcludeEndUserIds() []*string {
	return s.ExcludeEndUserIds
}

func (s *FilterUsersRequest) GetFilter() *string {
	return s.Filter
}

func (s *FilterUsersRequest) GetFilterMap() map[string]*string {
	return s.FilterMap
}

func (s *FilterUsersRequest) GetIncludeDesktopCount() *bool {
	return s.IncludeDesktopCount
}

func (s *FilterUsersRequest) GetIncludeDesktopGroupCount() *bool {
	return s.IncludeDesktopGroupCount
}

func (s *FilterUsersRequest) GetIncludeEndUserIds() []*string {
	return s.IncludeEndUserIds
}

func (s *FilterUsersRequest) GetIncludeOrgInfo() *bool {
	return s.IncludeOrgInfo
}

func (s *FilterUsersRequest) GetIncludeSupportIdps() *bool {
	return s.IncludeSupportIdps
}

func (s *FilterUsersRequest) GetIsQueryAllSubOrgs() *bool {
	return s.IsQueryAllSubOrgs
}

func (s *FilterUsersRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *FilterUsersRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *FilterUsersRequest) GetOrderParam() *FilterUsersRequestOrderParam {
	return s.OrderParam
}

func (s *FilterUsersRequest) GetOrgId() *string {
	return s.OrgId
}

func (s *FilterUsersRequest) GetOwnerType() *string {
	return s.OwnerType
}

func (s *FilterUsersRequest) GetPropertyFilterParam() []*FilterUsersRequestPropertyFilterParam {
	return s.PropertyFilterParam
}

func (s *FilterUsersRequest) GetPropertyKeyValueFilterParam() []*FilterUsersRequestPropertyKeyValueFilterParam {
	return s.PropertyKeyValueFilterParam
}

func (s *FilterUsersRequest) GetShowExtras() map[string]*string {
	return s.ShowExtras
}

func (s *FilterUsersRequest) GetStatus() *int32 {
	return s.Status
}

func (s *FilterUsersRequest) SetBusinessChannel(v string) *FilterUsersRequest {
	s.BusinessChannel = &v
	return s
}

func (s *FilterUsersRequest) SetExcludeEndUserIds(v []*string) *FilterUsersRequest {
	s.ExcludeEndUserIds = v
	return s
}

func (s *FilterUsersRequest) SetFilter(v string) *FilterUsersRequest {
	s.Filter = &v
	return s
}

func (s *FilterUsersRequest) SetFilterMap(v map[string]*string) *FilterUsersRequest {
	s.FilterMap = v
	return s
}

func (s *FilterUsersRequest) SetIncludeDesktopCount(v bool) *FilterUsersRequest {
	s.IncludeDesktopCount = &v
	return s
}

func (s *FilterUsersRequest) SetIncludeDesktopGroupCount(v bool) *FilterUsersRequest {
	s.IncludeDesktopGroupCount = &v
	return s
}

func (s *FilterUsersRequest) SetIncludeEndUserIds(v []*string) *FilterUsersRequest {
	s.IncludeEndUserIds = v
	return s
}

func (s *FilterUsersRequest) SetIncludeOrgInfo(v bool) *FilterUsersRequest {
	s.IncludeOrgInfo = &v
	return s
}

func (s *FilterUsersRequest) SetIncludeSupportIdps(v bool) *FilterUsersRequest {
	s.IncludeSupportIdps = &v
	return s
}

func (s *FilterUsersRequest) SetIsQueryAllSubOrgs(v bool) *FilterUsersRequest {
	s.IsQueryAllSubOrgs = &v
	return s
}

func (s *FilterUsersRequest) SetMaxResults(v int64) *FilterUsersRequest {
	s.MaxResults = &v
	return s
}

func (s *FilterUsersRequest) SetNextToken(v string) *FilterUsersRequest {
	s.NextToken = &v
	return s
}

func (s *FilterUsersRequest) SetOrderParam(v *FilterUsersRequestOrderParam) *FilterUsersRequest {
	s.OrderParam = v
	return s
}

func (s *FilterUsersRequest) SetOrgId(v string) *FilterUsersRequest {
	s.OrgId = &v
	return s
}

func (s *FilterUsersRequest) SetOwnerType(v string) *FilterUsersRequest {
	s.OwnerType = &v
	return s
}

func (s *FilterUsersRequest) SetPropertyFilterParam(v []*FilterUsersRequestPropertyFilterParam) *FilterUsersRequest {
	s.PropertyFilterParam = v
	return s
}

func (s *FilterUsersRequest) SetPropertyKeyValueFilterParam(v []*FilterUsersRequestPropertyKeyValueFilterParam) *FilterUsersRequest {
	s.PropertyKeyValueFilterParam = v
	return s
}

func (s *FilterUsersRequest) SetShowExtras(v map[string]*string) *FilterUsersRequest {
	s.ShowExtras = v
	return s
}

func (s *FilterUsersRequest) SetStatus(v int32) *FilterUsersRequest {
	s.Status = &v
	return s
}

func (s *FilterUsersRequest) Validate() error {
	if s.OrderParam != nil {
		if err := s.OrderParam.Validate(); err != nil {
			return err
		}
	}
	if s.PropertyFilterParam != nil {
		for _, item := range s.PropertyFilterParam {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PropertyKeyValueFilterParam != nil {
		for _, item := range s.PropertyKeyValueFilterParam {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type FilterUsersRequestOrderParam struct {
	// The field by which to sort the results.
	//
	// example:
	//
	// id
	OrderField *string `json:"OrderField,omitempty" xml:"OrderField,omitempty"`
	// The sort order.
	//
	// example:
	//
	// DESC
	OrderType *string `json:"OrderType,omitempty" xml:"OrderType,omitempty"`
}

func (s FilterUsersRequestOrderParam) String() string {
	return dara.Prettify(s)
}

func (s FilterUsersRequestOrderParam) GoString() string {
	return s.String()
}

func (s *FilterUsersRequestOrderParam) GetOrderField() *string {
	return s.OrderField
}

func (s *FilterUsersRequestOrderParam) GetOrderType() *string {
	return s.OrderType
}

func (s *FilterUsersRequestOrderParam) SetOrderField(v string) *FilterUsersRequestOrderParam {
	s.OrderField = &v
	return s
}

func (s *FilterUsersRequestOrderParam) SetOrderType(v string) *FilterUsersRequestOrderParam {
	s.OrderType = &v
	return s
}

func (s *FilterUsersRequestOrderParam) Validate() error {
	return dara.Validate(s)
}

type FilterUsersRequestPropertyFilterParam struct {
	// The ID of the attribute.
	//
	// example:
	//
	// 328
	PropertyId *int64 `json:"PropertyId,omitempty" xml:"PropertyId,omitempty"`
	// The IDs of the attribute values.
	//
	// example:
	//
	// 1255
	PropertyValueIds *string `json:"PropertyValueIds,omitempty" xml:"PropertyValueIds,omitempty"`
}

func (s FilterUsersRequestPropertyFilterParam) String() string {
	return dara.Prettify(s)
}

func (s FilterUsersRequestPropertyFilterParam) GoString() string {
	return s.String()
}

func (s *FilterUsersRequestPropertyFilterParam) GetPropertyId() *int64 {
	return s.PropertyId
}

func (s *FilterUsersRequestPropertyFilterParam) GetPropertyValueIds() *string {
	return s.PropertyValueIds
}

func (s *FilterUsersRequestPropertyFilterParam) SetPropertyId(v int64) *FilterUsersRequestPropertyFilterParam {
	s.PropertyId = &v
	return s
}

func (s *FilterUsersRequestPropertyFilterParam) SetPropertyValueIds(v string) *FilterUsersRequestPropertyFilterParam {
	s.PropertyValueIds = &v
	return s
}

func (s *FilterUsersRequestPropertyFilterParam) Validate() error {
	return dara.Validate(s)
}

type FilterUsersRequestPropertyKeyValueFilterParam struct {
	// The name of the attribute.
	//
	// example:
	//
	// job
	PropertyKey *string `json:"PropertyKey,omitempty" xml:"PropertyKey,omitempty"`
	// The values of the attribute.
	//
	// example:
	//
	// dev
	PropertyValues *string `json:"PropertyValues,omitempty" xml:"PropertyValues,omitempty"`
}

func (s FilterUsersRequestPropertyKeyValueFilterParam) String() string {
	return dara.Prettify(s)
}

func (s FilterUsersRequestPropertyKeyValueFilterParam) GoString() string {
	return s.String()
}

func (s *FilterUsersRequestPropertyKeyValueFilterParam) GetPropertyKey() *string {
	return s.PropertyKey
}

func (s *FilterUsersRequestPropertyKeyValueFilterParam) GetPropertyValues() *string {
	return s.PropertyValues
}

func (s *FilterUsersRequestPropertyKeyValueFilterParam) SetPropertyKey(v string) *FilterUsersRequestPropertyKeyValueFilterParam {
	s.PropertyKey = &v
	return s
}

func (s *FilterUsersRequestPropertyKeyValueFilterParam) SetPropertyValues(v string) *FilterUsersRequestPropertyKeyValueFilterParam {
	s.PropertyValues = &v
	return s
}

func (s *FilterUsersRequestPropertyKeyValueFilterParam) Validate() error {
	return dara.Validate(s)
}
