// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNacosSkillsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListNacosSkillsResponseBodyData) *ListNacosSkillsResponseBody
	GetData() *ListNacosSkillsResponseBodyData
	SetMaxResults(v int32) *ListNacosSkillsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListNacosSkillsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListNacosSkillsResponseBody
	GetRequestId() *string
}

type ListNacosSkillsResponseBody struct {
	// The total number of skills that match the query conditions, the page number, and the summary list of the current page.
	Data *ListNacosSkillsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The maximum number of records for a single request. This field is provided only when the backend returns it.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token used to query subsequent data. This field is provided only when the backend returns it.
	//
	// example:
	//
	// next-page-token
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListNacosSkillsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListNacosSkillsResponseBody) GoString() string {
	return s.String()
}

func (s *ListNacosSkillsResponseBody) GetData() *ListNacosSkillsResponseBodyData {
	return s.Data
}

func (s *ListNacosSkillsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNacosSkillsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNacosSkillsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNacosSkillsResponseBody) SetData(v *ListNacosSkillsResponseBodyData) *ListNacosSkillsResponseBody {
	s.Data = v
	return s
}

func (s *ListNacosSkillsResponseBody) SetMaxResults(v int32) *ListNacosSkillsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListNacosSkillsResponseBody) SetNextToken(v string) *ListNacosSkillsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListNacosSkillsResponseBody) SetRequestId(v string) *ListNacosSkillsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListNacosSkillsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListNacosSkillsResponseBodyData struct {
	// The summary information of the skills on the current page.
	PageItems []*ListNacosSkillsResponseBodyDataPageItems `json:"PageItems,omitempty" xml:"PageItems,omitempty" type:"Repeated"`
	// The page number of the current result page, which corresponds to the PageNo request parameter.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The total number of pages for the results that match the query conditions.
	//
	// example:
	//
	// 3
	PagesAvailable *int32 `json:"PagesAvailable,omitempty" xml:"PagesAvailable,omitempty"`
	// The total number of skills that match the query conditions.
	//
	// example:
	//
	// 21
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListNacosSkillsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListNacosSkillsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListNacosSkillsResponseBodyData) GetPageItems() []*ListNacosSkillsResponseBodyDataPageItems {
	return s.PageItems
}

func (s *ListNacosSkillsResponseBodyData) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListNacosSkillsResponseBodyData) GetPagesAvailable() *int32 {
	return s.PagesAvailable
}

func (s *ListNacosSkillsResponseBodyData) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListNacosSkillsResponseBodyData) SetPageItems(v []*ListNacosSkillsResponseBodyDataPageItems) *ListNacosSkillsResponseBodyData {
	s.PageItems = v
	return s
}

func (s *ListNacosSkillsResponseBodyData) SetPageNumber(v int32) *ListNacosSkillsResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListNacosSkillsResponseBodyData) SetPagesAvailable(v int32) *ListNacosSkillsResponseBodyData {
	s.PagesAvailable = &v
	return s
}

func (s *ListNacosSkillsResponseBodyData) SetTotalCount(v int32) *ListNacosSkillsResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListNacosSkillsResponseBodyData) Validate() error {
	if s.PageItems != nil {
		for _, item := range s.PageItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListNacosSkillsResponseBodyDataPageItems struct {
	// The business category tags of the skill, returned as a JSON array string.
	//
	// example:
	//
	// ["Customer service","Knowledge base"]
	BizTags *string `json:"BizTags,omitempty" xml:"BizTags,omitempty"`
	// The functional description of the skill.
	//
	// example:
	//
	// Customer service knowledge query
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The cumulative number of downloads for all versions of the skill.
	//
	// example:
	//
	// 10
	DownloadCount *int64 `json:"DownloadCount,omitempty" xml:"DownloadCount,omitempty"`
	// The draft mode. Valid values: VERSIONED (numbered draft mode, where each draft corresponds to a specific version number) and HEAD (workspace mode, which uses a permanent draft workspace for in-place overwriting and publishing version snapshots).
	//
	// example:
	//
	// HEAD
	DraftMode *string `json:"DraftMode,omitempty" xml:"DraftMode,omitempty"`
	// The version identifier of the draft currently being edited.
	//
	// example:
	//
	// HEAD
	EditingVersion *string `json:"EditingVersion,omitempty" xml:"EditingVersion,omitempty"`
	// Indicates whether the entire skill is enabled. This is independent of the online status of a single version.
	//
	// example:
	//
	// true
	Enable *bool `json:"Enable,omitempty" xml:"Enable,omitempty"`
	// The source tag of the skill, such as local.
	//
	// example:
	//
	// local
	From *string `json:"From,omitempty" xml:"From,omitempty"`
	// The mapping from version aliases to version identifiers. latest indicates the current latest version.
	//
	// example:
	//
	// {"latest":"0.0.1","stable":"0.0.1"}
	Labels map[string]*string `json:"Labels,omitempty" xml:"Labels,omitempty"`
	// The name of the skill.
	//
	// example:
	//
	// customer-service-skill
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the Nacos namespace to which the skill belongs.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The number of versions of the skill that are currently online.
	//
	// example:
	//
	// 1
	OnlineCnt *int32 `json:"OnlineCnt,omitempty" xml:"OnlineCnt,omitempty"`
	// The identity identifier of the skill owner.
	//
	// example:
	//
	// user123
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The version identifier of the working version submitted for review. To determine whether it is still under review, check the Status of this version.
	//
	// example:
	//
	// 0.0.2
	ReviewingVersion *string `json:"ReviewingVersion,omitempty" xml:"ReviewingVersion,omitempty"`
	// The visibility of the skill. Valid values: PUBLIC and PRIVATE.
	//
	// example:
	//
	// PRIVATE
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The time when the skill was last updated. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1760000001000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// Indicates whether the current caller identity can modify this skill.
	//
	// example:
	//
	// true
	Writeable *bool `json:"Writeable,omitempty" xml:"Writeable,omitempty"`
}

func (s ListNacosSkillsResponseBodyDataPageItems) String() string {
	return dara.Prettify(s)
}

func (s ListNacosSkillsResponseBodyDataPageItems) GoString() string {
	return s.String()
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetBizTags() *string {
	return s.BizTags
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetDescription() *string {
	return s.Description
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetDownloadCount() *int64 {
	return s.DownloadCount
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetDraftMode() *string {
	return s.DraftMode
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetEditingVersion() *string {
	return s.EditingVersion
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetEnable() *bool {
	return s.Enable
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetFrom() *string {
	return s.From
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetLabels() map[string]*string {
	return s.Labels
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetName() *string {
	return s.Name
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetOnlineCnt() *int32 {
	return s.OnlineCnt
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetOwner() *string {
	return s.Owner
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetReviewingVersion() *string {
	return s.ReviewingVersion
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetScope() *string {
	return s.Scope
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *ListNacosSkillsResponseBodyDataPageItems) GetWriteable() *bool {
	return s.Writeable
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetBizTags(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.BizTags = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetDescription(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.Description = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetDownloadCount(v int64) *ListNacosSkillsResponseBodyDataPageItems {
	s.DownloadCount = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetDraftMode(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.DraftMode = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetEditingVersion(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.EditingVersion = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetEnable(v bool) *ListNacosSkillsResponseBodyDataPageItems {
	s.Enable = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetFrom(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.From = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetLabels(v map[string]*string) *ListNacosSkillsResponseBodyDataPageItems {
	s.Labels = v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetName(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.Name = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetNamespaceId(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.NamespaceId = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetOnlineCnt(v int32) *ListNacosSkillsResponseBodyDataPageItems {
	s.OnlineCnt = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetOwner(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.Owner = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetReviewingVersion(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.ReviewingVersion = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetScope(v string) *ListNacosSkillsResponseBodyDataPageItems {
	s.Scope = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetUpdateTime(v int64) *ListNacosSkillsResponseBodyDataPageItems {
	s.UpdateTime = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) SetWriteable(v bool) *ListNacosSkillsResponseBodyDataPageItems {
	s.Writeable = &v
	return s
}

func (s *ListNacosSkillsResponseBodyDataPageItems) Validate() error {
	return dara.Validate(s)
}
