// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddMediaWorkflowRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *AddMediaWorkflowRequest
	GetName() *string
	SetOwnerAccount(v string) *AddMediaWorkflowRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *AddMediaWorkflowRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *AddMediaWorkflowRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *AddMediaWorkflowRequest
	GetResourceOwnerId() *int64
	SetTopology(v string) *AddMediaWorkflowRequest
	GetTopology() *string
	SetTriggerMode(v string) *AddMediaWorkflowRequest
	GetTriggerMode() *string
}

type AddMediaWorkflowRequest struct {
	// The name of the media workflow.
	//
	// - It cannot be an empty string.
	//
	// - Workflow names must be unique within the same account.
	//
	// - It can be up to 64 characters in length.
	//
	// - It must be encoded in UTF-8.
	//
	// This parameter is required.
	//
	// example:
	//
	// mediaworkflow-example
	Name                 *string `json:"Name,omitempty" xml:"Name,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The topology of the media workflow. The value is a JSON object that includes the activity list and activity dependencies. For more information, see the **Topology example*	- section below.
	//
	// > The region of OSS must be the same as the region of ApsaraVideo Media Processing.
	//
	// This parameter is required.
	Topology *string `json:"Topology,omitempty" xml:"Topology,omitempty"`
	// The trigger mode. Valid values:
	//
	// - **OssAutoTrigger**: automatically triggered.
	//
	// - **NotInAuto**: not automatically triggered.
	//
	// example:
	//
	// OssAutoTrigger
	TriggerMode *string `json:"TriggerMode,omitempty" xml:"TriggerMode,omitempty"`
}

func (s AddMediaWorkflowRequest) String() string {
	return dara.Prettify(s)
}

func (s AddMediaWorkflowRequest) GoString() string {
	return s.String()
}

func (s *AddMediaWorkflowRequest) GetName() *string {
	return s.Name
}

func (s *AddMediaWorkflowRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *AddMediaWorkflowRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *AddMediaWorkflowRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *AddMediaWorkflowRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *AddMediaWorkflowRequest) GetTopology() *string {
	return s.Topology
}

func (s *AddMediaWorkflowRequest) GetTriggerMode() *string {
	return s.TriggerMode
}

func (s *AddMediaWorkflowRequest) SetName(v string) *AddMediaWorkflowRequest {
	s.Name = &v
	return s
}

func (s *AddMediaWorkflowRequest) SetOwnerAccount(v string) *AddMediaWorkflowRequest {
	s.OwnerAccount = &v
	return s
}

func (s *AddMediaWorkflowRequest) SetOwnerId(v int64) *AddMediaWorkflowRequest {
	s.OwnerId = &v
	return s
}

func (s *AddMediaWorkflowRequest) SetResourceOwnerAccount(v string) *AddMediaWorkflowRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *AddMediaWorkflowRequest) SetResourceOwnerId(v int64) *AddMediaWorkflowRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *AddMediaWorkflowRequest) SetTopology(v string) *AddMediaWorkflowRequest {
	s.Topology = &v
	return s
}

func (s *AddMediaWorkflowRequest) SetTriggerMode(v string) *AddMediaWorkflowRequest {
	s.TriggerMode = &v
	return s
}

func (s *AddMediaWorkflowRequest) Validate() error {
	return dara.Validate(s)
}
