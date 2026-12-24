// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSmartCluster interface {
	dara.Model
	String() string
	GoString() string
	SetClusterType(v string) *SmartCluster
	GetClusterType() *string
	SetCreateTime(v string) *SmartCluster
	GetCreateTime() *string
	SetDatasetName(v string) *SmartCluster
	GetDatasetName() *string
	SetDescription(v string) *SmartCluster
	GetDescription() *string
	SetMetaLockVersion(v int64) *SmartCluster
	GetMetaLockVersion() *int64
	SetName(v string) *SmartCluster
	GetName() *string
	SetObjectId(v string) *SmartCluster
	GetObjectId() *string
	SetObjectStatus(v string) *SmartCluster
	GetObjectStatus() *string
	SetObjectType(v string) *SmartCluster
	GetObjectType() *string
	SetOwnerId(v string) *SmartCluster
	GetOwnerId() *string
	SetProjectName(v string) *SmartCluster
	GetProjectName() *string
	SetReason(v string) *SmartCluster
	GetReason() *string
	SetRule(v *SmartClusterRule) *SmartCluster
	GetRule() *SmartClusterRule
	SetRules(v []*SmartClusterRule) *SmartCluster
	GetRules() []*SmartClusterRule
	SetUpdateTime(v string) *SmartCluster
	GetUpdateTime() *string
}

type SmartCluster struct {
	ClusterType *string `json:"ClusterType,omitempty" xml:"ClusterType,omitempty"`
	CreateTime  *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	DatasetName *string `json:"DatasetName,omitempty" xml:"DatasetName,omitempty"`
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// 42
	MetaLockVersion *int64              `json:"MetaLockVersion,omitempty" xml:"MetaLockVersion,omitempty"`
	Name            *string             `json:"Name,omitempty" xml:"Name,omitempty"`
	ObjectId        *string             `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	ObjectStatus    *string             `json:"ObjectStatus,omitempty" xml:"ObjectStatus,omitempty"`
	ObjectType      *string             `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	OwnerId         *string             `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ProjectName     *string             `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	Reason          *string             `json:"Reason,omitempty" xml:"Reason,omitempty"`
	Rule            *SmartClusterRule   `json:"Rule,omitempty" xml:"Rule,omitempty"`
	Rules           []*SmartClusterRule `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
	UpdateTime      *string             `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s SmartCluster) String() string {
	return dara.Prettify(s)
}

func (s SmartCluster) GoString() string {
	return s.String()
}

func (s *SmartCluster) GetClusterType() *string {
	return s.ClusterType
}

func (s *SmartCluster) GetCreateTime() *string {
	return s.CreateTime
}

func (s *SmartCluster) GetDatasetName() *string {
	return s.DatasetName
}

func (s *SmartCluster) GetDescription() *string {
	return s.Description
}

func (s *SmartCluster) GetMetaLockVersion() *int64 {
	return s.MetaLockVersion
}

func (s *SmartCluster) GetName() *string {
	return s.Name
}

func (s *SmartCluster) GetObjectId() *string {
	return s.ObjectId
}

func (s *SmartCluster) GetObjectStatus() *string {
	return s.ObjectStatus
}

func (s *SmartCluster) GetObjectType() *string {
	return s.ObjectType
}

func (s *SmartCluster) GetOwnerId() *string {
	return s.OwnerId
}

func (s *SmartCluster) GetProjectName() *string {
	return s.ProjectName
}

func (s *SmartCluster) GetReason() *string {
	return s.Reason
}

func (s *SmartCluster) GetRule() *SmartClusterRule {
	return s.Rule
}

func (s *SmartCluster) GetRules() []*SmartClusterRule {
	return s.Rules
}

func (s *SmartCluster) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *SmartCluster) SetClusterType(v string) *SmartCluster {
	s.ClusterType = &v
	return s
}

func (s *SmartCluster) SetCreateTime(v string) *SmartCluster {
	s.CreateTime = &v
	return s
}

func (s *SmartCluster) SetDatasetName(v string) *SmartCluster {
	s.DatasetName = &v
	return s
}

func (s *SmartCluster) SetDescription(v string) *SmartCluster {
	s.Description = &v
	return s
}

func (s *SmartCluster) SetMetaLockVersion(v int64) *SmartCluster {
	s.MetaLockVersion = &v
	return s
}

func (s *SmartCluster) SetName(v string) *SmartCluster {
	s.Name = &v
	return s
}

func (s *SmartCluster) SetObjectId(v string) *SmartCluster {
	s.ObjectId = &v
	return s
}

func (s *SmartCluster) SetObjectStatus(v string) *SmartCluster {
	s.ObjectStatus = &v
	return s
}

func (s *SmartCluster) SetObjectType(v string) *SmartCluster {
	s.ObjectType = &v
	return s
}

func (s *SmartCluster) SetOwnerId(v string) *SmartCluster {
	s.OwnerId = &v
	return s
}

func (s *SmartCluster) SetProjectName(v string) *SmartCluster {
	s.ProjectName = &v
	return s
}

func (s *SmartCluster) SetReason(v string) *SmartCluster {
	s.Reason = &v
	return s
}

func (s *SmartCluster) SetRule(v *SmartClusterRule) *SmartCluster {
	s.Rule = v
	return s
}

func (s *SmartCluster) SetRules(v []*SmartClusterRule) *SmartCluster {
	s.Rules = v
	return s
}

func (s *SmartCluster) SetUpdateTime(v string) *SmartCluster {
	s.UpdateTime = &v
	return s
}

func (s *SmartCluster) Validate() error {
	if s.Rule != nil {
		if err := s.Rule.Validate(); err != nil {
			return err
		}
	}
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
