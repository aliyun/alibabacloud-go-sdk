// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNacosSkillDetailResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetNacosSkillDetailResponseBodyData) *GetNacosSkillDetailResponseBody
	GetData() *GetNacosSkillDetailResponseBodyData
	SetRequestId(v string) *GetNacosSkillDetailResponseBody
	GetRequestId() *string
}

type GetNacosSkillDetailResponseBody struct {
	// The version summaries, tags, enabled status, and ownership information of the skill.
	Data *GetNacosSkillDetailResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetNacosSkillDetailResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetNacosSkillDetailResponseBody) GoString() string {
	return s.String()
}

func (s *GetNacosSkillDetailResponseBody) GetData() *GetNacosSkillDetailResponseBodyData {
	return s.Data
}

func (s *GetNacosSkillDetailResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetNacosSkillDetailResponseBody) SetData(v *GetNacosSkillDetailResponseBodyData) *GetNacosSkillDetailResponseBody {
	s.Data = v
	return s
}

func (s *GetNacosSkillDetailResponseBody) SetRequestId(v string) *GetNacosSkillDetailResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetNacosSkillDetailResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetNacosSkillDetailResponseBodyData struct {
	// The business category tags of the skill, returned as a JSON array string.
	//
	// example:
	//
	// ["Customer service","Knowledge base"]
	BizTags *string `json:"BizTags,omitempty" xml:"BizTags,omitempty"`
	// The feature description of the skill.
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
	// The draft mode. Valid values: VERSIONED and HEAD. VERSIONED indicates the numbered mode where each draft corresponds to a specific version number. HEAD indicates the workspace mode, which is a permanent draft workspace that overwrites in place and publishes version snapshots.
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
	// Specifies whether the entire skill is enabled, which is independent of the online status of a single version.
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
	// The version identifier of the working version submitted for review. To determine whether it is still under review, check the Status of the version.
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
	// The last update time of the skill. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1760000001000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The summary information of each version of the skill.
	Versions []*GetNacosSkillDetailResponseBodyDataVersions `json:"Versions,omitempty" xml:"Versions,omitempty" type:"Repeated"`
	// Specifies whether the current caller identity can modify the skill.
	//
	// example:
	//
	// true
	Writeable *bool `json:"Writeable,omitempty" xml:"Writeable,omitempty"`
}

func (s GetNacosSkillDetailResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetNacosSkillDetailResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetNacosSkillDetailResponseBodyData) GetBizTags() *string {
	return s.BizTags
}

func (s *GetNacosSkillDetailResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetNacosSkillDetailResponseBodyData) GetDownloadCount() *int64 {
	return s.DownloadCount
}

func (s *GetNacosSkillDetailResponseBodyData) GetDraftMode() *string {
	return s.DraftMode
}

func (s *GetNacosSkillDetailResponseBodyData) GetEditingVersion() *string {
	return s.EditingVersion
}

func (s *GetNacosSkillDetailResponseBodyData) GetEnable() *bool {
	return s.Enable
}

func (s *GetNacosSkillDetailResponseBodyData) GetFrom() *string {
	return s.From
}

func (s *GetNacosSkillDetailResponseBodyData) GetLabels() map[string]*string {
	return s.Labels
}

func (s *GetNacosSkillDetailResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetNacosSkillDetailResponseBodyData) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *GetNacosSkillDetailResponseBodyData) GetOnlineCnt() *int32 {
	return s.OnlineCnt
}

func (s *GetNacosSkillDetailResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetNacosSkillDetailResponseBodyData) GetReviewingVersion() *string {
	return s.ReviewingVersion
}

func (s *GetNacosSkillDetailResponseBodyData) GetScope() *string {
	return s.Scope
}

func (s *GetNacosSkillDetailResponseBodyData) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetNacosSkillDetailResponseBodyData) GetVersions() []*GetNacosSkillDetailResponseBodyDataVersions {
	return s.Versions
}

func (s *GetNacosSkillDetailResponseBodyData) GetWriteable() *bool {
	return s.Writeable
}

func (s *GetNacosSkillDetailResponseBodyData) SetBizTags(v string) *GetNacosSkillDetailResponseBodyData {
	s.BizTags = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetDescription(v string) *GetNacosSkillDetailResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetDownloadCount(v int64) *GetNacosSkillDetailResponseBodyData {
	s.DownloadCount = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetDraftMode(v string) *GetNacosSkillDetailResponseBodyData {
	s.DraftMode = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetEditingVersion(v string) *GetNacosSkillDetailResponseBodyData {
	s.EditingVersion = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetEnable(v bool) *GetNacosSkillDetailResponseBodyData {
	s.Enable = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetFrom(v string) *GetNacosSkillDetailResponseBodyData {
	s.From = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetLabels(v map[string]*string) *GetNacosSkillDetailResponseBodyData {
	s.Labels = v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetName(v string) *GetNacosSkillDetailResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetNamespaceId(v string) *GetNacosSkillDetailResponseBodyData {
	s.NamespaceId = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetOnlineCnt(v int32) *GetNacosSkillDetailResponseBodyData {
	s.OnlineCnt = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetOwner(v string) *GetNacosSkillDetailResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetReviewingVersion(v string) *GetNacosSkillDetailResponseBodyData {
	s.ReviewingVersion = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetScope(v string) *GetNacosSkillDetailResponseBodyData {
	s.Scope = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetUpdateTime(v int64) *GetNacosSkillDetailResponseBodyData {
	s.UpdateTime = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetVersions(v []*GetNacosSkillDetailResponseBodyDataVersions) *GetNacosSkillDetailResponseBodyData {
	s.Versions = v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) SetWriteable(v bool) *GetNacosSkillDetailResponseBodyData {
	s.Writeable = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyData) Validate() error {
	if s.Versions != nil {
		for _, item := range s.Versions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetNacosSkillDetailResponseBodyDataVersions struct {
	// The author identifier of the version.
	//
	// example:
	//
	// user123
	Author *string `json:"Author,omitempty" xml:"Author,omitempty"`
	// The change description provided when the version is committed.
	//
	// example:
	//
	// Update customer service knowledge query description
	CommitMsg *string `json:"CommitMsg,omitempty" xml:"CommitMsg,omitempty"`
	// The creation time of the version. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1760000000000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The feature description of the skill for the version.
	//
	// example:
	//
	// Customer service knowledge query
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The cumulative number of downloads for the version.
	//
	// example:
	//
	// 10
	DownloadCount *int64 `json:"DownloadCount,omitempty" xml:"DownloadCount,omitempty"`
	// The JSON string of the release pipeline information, including the review status and scan results. This field may not be returned.
	//
	// example:
	//
	// {"status":"APPROVED","pipeline":[]}
	PublishPipelineInfo *string `json:"PublishPipelineInfo,omitempty" xml:"PublishPipelineInfo,omitempty"`
	// The version status. Valid values: draft, reviewing, reviewed, online, and offline. The value reviewed indicates that the review is complete. For the review result, refer to PublishPipelineInfo.
	//
	// example:
	//
	// online
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The last update time of the version. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1760000001000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The identifier of the skill version.
	//
	// example:
	//
	// 0.0.1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetNacosSkillDetailResponseBodyDataVersions) String() string {
	return dara.Prettify(s)
}

func (s GetNacosSkillDetailResponseBodyDataVersions) GoString() string {
	return s.String()
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetAuthor() *string {
	return s.Author
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetCommitMsg() *string {
	return s.CommitMsg
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetDescription() *string {
	return s.Description
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetDownloadCount() *int64 {
	return s.DownloadCount
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetPublishPipelineInfo() *string {
	return s.PublishPipelineInfo
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetStatus() *string {
	return s.Status
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) GetVersion() *string {
	return s.Version
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetAuthor(v string) *GetNacosSkillDetailResponseBodyDataVersions {
	s.Author = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetCommitMsg(v string) *GetNacosSkillDetailResponseBodyDataVersions {
	s.CommitMsg = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetCreateTime(v int64) *GetNacosSkillDetailResponseBodyDataVersions {
	s.CreateTime = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetDescription(v string) *GetNacosSkillDetailResponseBodyDataVersions {
	s.Description = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetDownloadCount(v int64) *GetNacosSkillDetailResponseBodyDataVersions {
	s.DownloadCount = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetPublishPipelineInfo(v string) *GetNacosSkillDetailResponseBodyDataVersions {
	s.PublishPipelineInfo = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetStatus(v string) *GetNacosSkillDetailResponseBodyDataVersions {
	s.Status = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetUpdateTime(v int64) *GetNacosSkillDetailResponseBodyDataVersions {
	s.UpdateTime = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) SetVersion(v string) *GetNacosSkillDetailResponseBodyDataVersions {
	s.Version = &v
	return s
}

func (s *GetNacosSkillDetailResponseBodyDataVersions) Validate() error {
	return dara.Validate(s)
}
