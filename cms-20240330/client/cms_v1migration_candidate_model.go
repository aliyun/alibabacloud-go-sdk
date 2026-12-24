// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCmsV1MigrationCandidate interface {
	dara.Model
	String() string
	GoString() string
	SetGroupName(v string) *CmsV1MigrationCandidate
	GetGroupName() *string
	SetMigrationStatus(v string) *CmsV1MigrationCandidate
	GetMigrationStatus() *string
	SetObserveGroupId(v string) *CmsV1MigrationCandidate
	GetObserveGroupId() *string
	SetOriginGroupId(v string) *CmsV1MigrationCandidate
	GetOriginGroupId() *string
	SetRejectionReason(v string) *CmsV1MigrationCandidate
	GetRejectionReason() *string
	SetSelectable(v bool) *CmsV1MigrationCandidate
	GetSelectable() *bool
	SetSourceReadOnly(v bool) *CmsV1MigrationCandidate
	GetSourceReadOnly() *bool
	SetSourceType(v string) *CmsV1MigrationCandidate
	GetSourceType() *string
	SetTargetGroupName(v string) *CmsV1MigrationCandidate
	GetTargetGroupName() *string
}

type CmsV1MigrationCandidate struct {
	// 源应用分组名称。
	//
	// example:
	//
	// order-service
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// 来源分组当前迁移或接管状态。NOT_MIGRATED 表示未迁移，PROCESSING 表示处理中，MIGRATED 表示已完成迁移。历史任务缺少源只读证明时，可通过 rejectionReason 返回 NEEDS_REVIEW。
	//
	// example:
	//
	// PROCESSING
	MigrationStatus *string `json:"migrationStatus,omitempty" xml:"migrationStatus,omitempty"`
	// 目标观测分组 ID。
	//
	// example:
	//
	// og-0123456789abcdef
	ObserveGroupId *string `json:"observeGroupId,omitempty" xml:"observeGroupId,omitempty"`
	// 源云监控 1.0 应用分组 ID。
	//
	// example:
	//
	// 247675311
	OriginGroupId *string `json:"originGroupId,omitempty" xml:"originGroupId,omitempty"`
	// 不可选择的原因。
	//
	// example:
	//
	// NEEDS_REVIEW
	RejectionReason *string `json:"rejectionReason,omitempty" xml:"rejectionReason,omitempty"`
	// 是否允许选择迁移。
	//
	// example:
	//
	// false
	Selectable *bool `json:"selectable,omitempty" xml:"selectable,omitempty"`
	// 源 1.0 分组是否已持久只读。
	//
	// example:
	//
	// false
	SourceReadOnly *bool `json:"sourceReadOnly,omitempty" xml:"sourceReadOnly,omitempty"`
	// 来源应用分组类型。custom 为自定义分组，tag 为标签分组，regMgr 为资源组分组。
	//
	// example:
	//
	// custom
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
	// 目标观测分组名称。
	//
	// example:
	//
	// order-service
	TargetGroupName *string `json:"targetGroupName,omitempty" xml:"targetGroupName,omitempty"`
}

func (s CmsV1MigrationCandidate) String() string {
	return dara.Prettify(s)
}

func (s CmsV1MigrationCandidate) GoString() string {
	return s.String()
}

func (s *CmsV1MigrationCandidate) GetGroupName() *string {
	return s.GroupName
}

func (s *CmsV1MigrationCandidate) GetMigrationStatus() *string {
	return s.MigrationStatus
}

func (s *CmsV1MigrationCandidate) GetObserveGroupId() *string {
	return s.ObserveGroupId
}

func (s *CmsV1MigrationCandidate) GetOriginGroupId() *string {
	return s.OriginGroupId
}

func (s *CmsV1MigrationCandidate) GetRejectionReason() *string {
	return s.RejectionReason
}

func (s *CmsV1MigrationCandidate) GetSelectable() *bool {
	return s.Selectable
}

func (s *CmsV1MigrationCandidate) GetSourceReadOnly() *bool {
	return s.SourceReadOnly
}

func (s *CmsV1MigrationCandidate) GetSourceType() *string {
	return s.SourceType
}

func (s *CmsV1MigrationCandidate) GetTargetGroupName() *string {
	return s.TargetGroupName
}

func (s *CmsV1MigrationCandidate) SetGroupName(v string) *CmsV1MigrationCandidate {
	s.GroupName = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetMigrationStatus(v string) *CmsV1MigrationCandidate {
	s.MigrationStatus = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetObserveGroupId(v string) *CmsV1MigrationCandidate {
	s.ObserveGroupId = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetOriginGroupId(v string) *CmsV1MigrationCandidate {
	s.OriginGroupId = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetRejectionReason(v string) *CmsV1MigrationCandidate {
	s.RejectionReason = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetSelectable(v bool) *CmsV1MigrationCandidate {
	s.Selectable = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetSourceReadOnly(v bool) *CmsV1MigrationCandidate {
	s.SourceReadOnly = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetSourceType(v string) *CmsV1MigrationCandidate {
	s.SourceType = &v
	return s
}

func (s *CmsV1MigrationCandidate) SetTargetGroupName(v string) *CmsV1MigrationCandidate {
	s.TargetGroupName = &v
	return s
}

func (s *CmsV1MigrationCandidate) Validate() error {
	return dara.Validate(s)
}
