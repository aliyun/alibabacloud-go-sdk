// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCmsV1MigrationPreview interface {
	dara.Model
	String() string
	GoString() string
	SetChecks(v []*CmsV1MigrationCheck) *CmsV1MigrationPreview
	GetChecks() []*CmsV1MigrationCheck
	SetGroupName(v string) *CmsV1MigrationPreview
	GetGroupName() *string
	SetMigratable(v bool) *CmsV1MigrationPreview
	GetMigratable() *bool
	SetObserveGroupId(v string) *CmsV1MigrationPreview
	GetObserveGroupId() *string
	SetOriginGroupId(v string) *CmsV1MigrationPreview
	GetOriginGroupId() *string
	SetReason(v string) *CmsV1MigrationPreview
	GetReason() *string
	SetSourceReadOnly(v bool) *CmsV1MigrationPreview
	GetSourceReadOnly() *bool
	SetSourceType(v string) *CmsV1MigrationPreview
	GetSourceType() *string
	SetTargetGroupName(v string) *CmsV1MigrationPreview
	GetTargetGroupName() *string
}

type CmsV1MigrationPreview struct {
	// 名称和资源支持等分项检查结果。
	Checks []*CmsV1MigrationCheck `json:"checks,omitempty" xml:"checks,omitempty" type:"Repeated"`
	// 源应用分组名称。
	//
	// example:
	//
	// order-service
	GroupName *string `json:"groupName,omitempty" xml:"groupName,omitempty"`
	// 是否通过预检。
	//
	// example:
	//
	// false
	Migratable *bool `json:"migratable,omitempty" xml:"migratable,omitempty"`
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
	// 预检失败原因。
	//
	// example:
	//
	// NAME_INVALID
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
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

func (s CmsV1MigrationPreview) String() string {
	return dara.Prettify(s)
}

func (s CmsV1MigrationPreview) GoString() string {
	return s.String()
}

func (s *CmsV1MigrationPreview) GetChecks() []*CmsV1MigrationCheck {
	return s.Checks
}

func (s *CmsV1MigrationPreview) GetGroupName() *string {
	return s.GroupName
}

func (s *CmsV1MigrationPreview) GetMigratable() *bool {
	return s.Migratable
}

func (s *CmsV1MigrationPreview) GetObserveGroupId() *string {
	return s.ObserveGroupId
}

func (s *CmsV1MigrationPreview) GetOriginGroupId() *string {
	return s.OriginGroupId
}

func (s *CmsV1MigrationPreview) GetReason() *string {
	return s.Reason
}

func (s *CmsV1MigrationPreview) GetSourceReadOnly() *bool {
	return s.SourceReadOnly
}

func (s *CmsV1MigrationPreview) GetSourceType() *string {
	return s.SourceType
}

func (s *CmsV1MigrationPreview) GetTargetGroupName() *string {
	return s.TargetGroupName
}

func (s *CmsV1MigrationPreview) SetChecks(v []*CmsV1MigrationCheck) *CmsV1MigrationPreview {
	s.Checks = v
	return s
}

func (s *CmsV1MigrationPreview) SetGroupName(v string) *CmsV1MigrationPreview {
	s.GroupName = &v
	return s
}

func (s *CmsV1MigrationPreview) SetMigratable(v bool) *CmsV1MigrationPreview {
	s.Migratable = &v
	return s
}

func (s *CmsV1MigrationPreview) SetObserveGroupId(v string) *CmsV1MigrationPreview {
	s.ObserveGroupId = &v
	return s
}

func (s *CmsV1MigrationPreview) SetOriginGroupId(v string) *CmsV1MigrationPreview {
	s.OriginGroupId = &v
	return s
}

func (s *CmsV1MigrationPreview) SetReason(v string) *CmsV1MigrationPreview {
	s.Reason = &v
	return s
}

func (s *CmsV1MigrationPreview) SetSourceReadOnly(v bool) *CmsV1MigrationPreview {
	s.SourceReadOnly = &v
	return s
}

func (s *CmsV1MigrationPreview) SetSourceType(v string) *CmsV1MigrationPreview {
	s.SourceType = &v
	return s
}

func (s *CmsV1MigrationPreview) SetTargetGroupName(v string) *CmsV1MigrationPreview {
	s.TargetGroupName = &v
	return s
}

func (s *CmsV1MigrationPreview) Validate() error {
	if s.Checks != nil {
		for _, item := range s.Checks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
