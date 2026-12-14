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
	// The list of object types, which is fixed to CONTACT, CONTACT_GROUP, ALERT_ROBOT, and WEBHOOK, returned as a string array and excluding on-call schedules.
	ObjectTypes []*string `json:"objectTypes,omitempty" xml:"objectTypes,omitempty" type:"Repeated"`
	// The Boolean value that indicates whether a consistent snapshot is guaranteed during detection. For the current phase, an instantaneous snapshot for the entire account is not guaranteed, and the read start and end times are provided separately.
	//
	// example:
	//
	// true
	SnapshotConsistentAcrossDetection *bool `json:"snapshotConsistentAcrossDetection,omitempty" xml:"snapshotConsistentAcrossDetection,omitempty"`
	// The list of source systems, which is fixed to CMS and ARMS and returned as a string array.
	SourceSystems []*string `json:"sourceSystems,omitempty" xml:"sourceSystems,omitempty" type:"Repeated"`
	// The target system, which is fixed to OBS and represents the reference object for CMS 2.0.
	//
	// example:
	//
	// OBS
	TargetSystem *string `json:"targetSystem,omitempty" xml:"targetSystem,omitempty"`
	// The Boolean value that indicates whether to filter by workspace. For the current phase, this is fixed to the full account scope and is not filtered by workspace.
	//
	// example:
	//
	// true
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
