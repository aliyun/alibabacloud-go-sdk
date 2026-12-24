// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictScope interface {
	dara.Model
	String() string
	GoString() string
	SetObjectTypes(v []*string) *AlertTargetConflictScope
	GetObjectTypes() []*string
	SetSnapshotConsistentAcrossDetection(v bool) *AlertTargetConflictScope
	GetSnapshotConsistentAcrossDetection() *bool
	SetSourceSystems(v []*string) *AlertTargetConflictScope
	GetSourceSystems() []*string
	SetTargetSystem(v string) *AlertTargetConflictScope
	GetTargetSystem() *string
	SetWorkspaceFiltered(v bool) *AlertTargetConflictScope
	GetWorkspaceFiltered() *bool
}

type AlertTargetConflictScope struct {
	// 固定为 CONTACT、CONTACT_GROUP、ALERT_ROBOT、WEBHOOK，字符串数组，不含排班。
	ObjectTypes []*string `json:"objectTypes,omitempty" xml:"objectTypes,omitempty" type:"Repeated"`
	// 布尔值，本期不承诺整户单瞬间快照，读取起止时间仍单独提供。
	SnapshotConsistentAcrossDetection *bool `json:"snapshotConsistentAcrossDetection,omitempty" xml:"snapshotConsistentAcrossDetection,omitempty"`
	// 固定为 CMS、ARMS，类型为字符串数组。
	SourceSystems []*string `json:"sourceSystems,omitempty" xml:"sourceSystems,omitempty" type:"Repeated"`
	// 固定为 OBS，表示 CMS 2.0 对照对象。
	TargetSystem *string `json:"targetSystem,omitempty" xml:"targetSystem,omitempty"`
	// 布尔值，本期固定账号完整范围，不按工作空间过滤。
	WorkspaceFiltered *bool `json:"workspaceFiltered,omitempty" xml:"workspaceFiltered,omitempty"`
}

func (s AlertTargetConflictScope) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictScope) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictScope) GetObjectTypes() []*string {
	return s.ObjectTypes
}

func (s *AlertTargetConflictScope) GetSnapshotConsistentAcrossDetection() *bool {
	return s.SnapshotConsistentAcrossDetection
}

func (s *AlertTargetConflictScope) GetSourceSystems() []*string {
	return s.SourceSystems
}

func (s *AlertTargetConflictScope) GetTargetSystem() *string {
	return s.TargetSystem
}

func (s *AlertTargetConflictScope) GetWorkspaceFiltered() *bool {
	return s.WorkspaceFiltered
}

func (s *AlertTargetConflictScope) SetObjectTypes(v []*string) *AlertTargetConflictScope {
	s.ObjectTypes = v
	return s
}

func (s *AlertTargetConflictScope) SetSnapshotConsistentAcrossDetection(v bool) *AlertTargetConflictScope {
	s.SnapshotConsistentAcrossDetection = &v
	return s
}

func (s *AlertTargetConflictScope) SetSourceSystems(v []*string) *AlertTargetConflictScope {
	s.SourceSystems = v
	return s
}

func (s *AlertTargetConflictScope) SetTargetSystem(v string) *AlertTargetConflictScope {
	s.TargetSystem = &v
	return s
}

func (s *AlertTargetConflictScope) SetWorkspaceFiltered(v bool) *AlertTargetConflictScope {
	s.WorkspaceFiltered = &v
	return s
}

func (s *AlertTargetConflictScope) Validate() error {
	return dara.Validate(s)
}
