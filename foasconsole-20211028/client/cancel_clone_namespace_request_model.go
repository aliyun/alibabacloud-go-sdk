// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelCloneNamespaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *CancelCloneNamespaceRequest
	GetInstanceId() *string
	SetNamespace(v string) *CancelCloneNamespaceRequest
	GetNamespace() *string
	SetRegion(v string) *CancelCloneNamespaceRequest
	GetRegion() *string
}

type CancelCloneNamespaceRequest struct {
	// The ID of the source workspace. Set this parameter to the SourceInstanceId value specified when the cloning task was initiated.
	//
	// This parameter is required.
	//
	// example:
	//
	// f-cn-wwo36qj****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the source project workspace. Set this parameter to the SourceNamespace value specified when the cloning task was initiated.
	//
	// This parameter is required.
	//
	// example:
	//
	// di-59084344584****
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The region ID of the cloning task.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
}

func (s CancelCloneNamespaceRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelCloneNamespaceRequest) GoString() string {
	return s.String()
}

func (s *CancelCloneNamespaceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CancelCloneNamespaceRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *CancelCloneNamespaceRequest) GetRegion() *string {
	return s.Region
}

func (s *CancelCloneNamespaceRequest) SetInstanceId(v string) *CancelCloneNamespaceRequest {
	s.InstanceId = &v
	return s
}

func (s *CancelCloneNamespaceRequest) SetNamespace(v string) *CancelCloneNamespaceRequest {
	s.Namespace = &v
	return s
}

func (s *CancelCloneNamespaceRequest) SetRegion(v string) *CancelCloneNamespaceRequest {
	s.Region = &v
	return s
}

func (s *CancelCloneNamespaceRequest) Validate() error {
	return dara.Validate(s)
}
