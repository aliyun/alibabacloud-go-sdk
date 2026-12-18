// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMemoryStoreRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateMemoryStoreRequestBody) *CreateMemoryStoreRequest
	GetBody() *CreateMemoryStoreRequestBody
	SetClientToken(v string) *CreateMemoryStoreRequest
	GetClientToken() *string
}

type CreateMemoryStoreRequest struct {
	// The request to create a memory store.
	//
	// This parameter is required.
	Body *CreateMemoryStoreRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The client token.
	//
	// example:
	//
	// memory-store-create-20260909-001
	ClientToken *string `json:"clientToken,omitempty" xml:"clientToken,omitempty"`
}

func (s CreateMemoryStoreRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreRequest) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreRequest) GetBody() *CreateMemoryStoreRequestBody {
	return s.Body
}

func (s *CreateMemoryStoreRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateMemoryStoreRequest) SetBody(v *CreateMemoryStoreRequestBody) *CreateMemoryStoreRequest {
	s.Body = v
	return s
}

func (s *CreateMemoryStoreRequest) SetClientToken(v string) *CreateMemoryStoreRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateMemoryStoreRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryStoreRequestBody struct {
	// The description of the memory store. The description can be up to 1,024 characters in length.
	//
	// example:
	//
	// Used to store long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The data encryption settings.
	Encryption *CreateMemoryStoreRequestBodyEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The custom extraction instructions. The instructions can be up to 4,096 characters in length.
	//
	// example:
	//
	// Extract only long-term preferences explicitly expressed by the user
	ExtractInstructions *string `json:"extractInstructions,omitempty" xml:"extractInstructions,omitempty"`
	// The name of the memory store. The name must be 1 to 64 characters in length and can contain only lowercase letters, digits, and hyphens (-). The name cannot be modified after creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-memory
	MemoryStoreName *string `json:"memoryStoreName,omitempty" xml:"memoryStoreName,omitempty"`
	// Optional. Select an AgentLoop AgentSpace in the same region as the memory store. The system continuously imports trajectories in the background based on the configuration.
	Source *CreateMemoryStoreRequestBodySource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
}

func (s CreateMemoryStoreRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreRequestBody) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreRequestBody) GetDescription() *string {
	return s.Description
}

func (s *CreateMemoryStoreRequestBody) GetEncryption() *CreateMemoryStoreRequestBodyEncryption {
	return s.Encryption
}

func (s *CreateMemoryStoreRequestBody) GetExtractInstructions() *string {
	return s.ExtractInstructions
}

func (s *CreateMemoryStoreRequestBody) GetMemoryStoreName() *string {
	return s.MemoryStoreName
}

func (s *CreateMemoryStoreRequestBody) GetSource() *CreateMemoryStoreRequestBodySource {
	return s.Source
}

func (s *CreateMemoryStoreRequestBody) SetDescription(v string) *CreateMemoryStoreRequestBody {
	s.Description = &v
	return s
}

func (s *CreateMemoryStoreRequestBody) SetEncryption(v *CreateMemoryStoreRequestBodyEncryption) *CreateMemoryStoreRequestBody {
	s.Encryption = v
	return s
}

func (s *CreateMemoryStoreRequestBody) SetExtractInstructions(v string) *CreateMemoryStoreRequestBody {
	s.ExtractInstructions = &v
	return s
}

func (s *CreateMemoryStoreRequestBody) SetMemoryStoreName(v string) *CreateMemoryStoreRequestBody {
	s.MemoryStoreName = &v
	return s
}

func (s *CreateMemoryStoreRequestBody) SetSource(v *CreateMemoryStoreRequestBodySource) *CreateMemoryStoreRequestBody {
	s.Source = v
	return s
}

func (s *CreateMemoryStoreRequestBody) Validate() error {
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	if s.Source != nil {
		if err := s.Source.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryStoreRequestBodyEncryption struct {
	// The customer key ID.
	//
	// example:
	//
	// key-example
	KeyId *string `json:"keyId,omitempty" xml:"keyId,omitempty"`
	// The encryption mode.
	//
	// example:
	//
	// NONE
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s CreateMemoryStoreRequestBodyEncryption) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreRequestBodyEncryption) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreRequestBodyEncryption) GetKeyId() *string {
	return s.KeyId
}

func (s *CreateMemoryStoreRequestBodyEncryption) GetMode() *string {
	return s.Mode
}

func (s *CreateMemoryStoreRequestBodyEncryption) SetKeyId(v string) *CreateMemoryStoreRequestBodyEncryption {
	s.KeyId = &v
	return s
}

func (s *CreateMemoryStoreRequestBodyEncryption) SetMode(v string) *CreateMemoryStoreRequestBodyEncryption {
	s.Mode = &v
	return s
}

func (s *CreateMemoryStoreRequestBodyEncryption) Validate() error {
	return dara.Validate(s)
}

type CreateMemoryStoreRequestBodySource struct {
	// Required when source is specified. Select an AgentLoop AgentSpace and trajectory filter conditions.
	Resource *CreateMemoryStoreRequestBodySourceResource `json:"resource,omitempty" xml:"resource,omitempty" type:"Struct"`
	// Required when source is specified. Set the value to TRAJECTORY, which indicates that AgentLoop trajectories are imported.
	//
	// example:
	//
	// TRAJECTORY
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateMemoryStoreRequestBodySource) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreRequestBodySource) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreRequestBodySource) GetResource() *CreateMemoryStoreRequestBodySourceResource {
	return s.Resource
}

func (s *CreateMemoryStoreRequestBodySource) GetType() *string {
	return s.Type
}

func (s *CreateMemoryStoreRequestBodySource) SetResource(v *CreateMemoryStoreRequestBodySourceResource) *CreateMemoryStoreRequestBodySource {
	s.Resource = v
	return s
}

func (s *CreateMemoryStoreRequestBodySource) SetType(v string) *CreateMemoryStoreRequestBodySource {
	s.Type = &v
	return s
}

func (s *CreateMemoryStoreRequestBodySource) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryStoreRequestBodySourceResource struct {
	// Specifies an exact match for the primary agent name. If this parameter is omitted or an empty array is passed, all agents are imported.
	AgentIds []*string `json:"agentIds,omitempty" xml:"agentIds,omitempty" type:"Repeated"`
	// Matches any agent name in the trajectory. If this parameter is omitted or an empty array is passed, all agents are matched.
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// Required when source is specified. Enter the name of the AgentLoop space to which the source belongs. The space must be in the same region as the workspace to which the memory store belongs. The system resolves the trajectory storage location in the background.
	//
	// example:
	//
	// support-demo
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The start time for reading trajectories based on the trajectory reception time, in ISO 8601 format. If this parameter is omitted, the import starts from the creation time of the memory store.
	//
	// example:
	//
	// 2026-12-02T06:00:00Z
	BeginTime *string `json:"beginTime,omitempty" xml:"beginTime,omitempty"`
	// A non-negative integer. If this parameter is omitted, no limit is applied.
	//
	// example:
	//
	// 3
	MinStepCount *int32 `json:"minStepCount,omitempty" xml:"minStepCount,omitempty"`
	// Matches any service name. A trailing asterisk (*) is supported in the name. If this parameter is omitted or an empty array is passed, all services are matched.
	ServiceNames []*string `json:"serviceNames,omitempty" xml:"serviceNames,omitempty" type:"Repeated"`
}

func (s CreateMemoryStoreRequestBodySourceResource) String() string {
	return dara.Prettify(s)
}

func (s CreateMemoryStoreRequestBodySourceResource) GoString() string {
	return s.String()
}

func (s *CreateMemoryStoreRequestBodySourceResource) GetAgentIds() []*string {
	return s.AgentIds
}

func (s *CreateMemoryStoreRequestBodySourceResource) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *CreateMemoryStoreRequestBodySourceResource) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *CreateMemoryStoreRequestBodySourceResource) GetBeginTime() *string {
	return s.BeginTime
}

func (s *CreateMemoryStoreRequestBodySourceResource) GetMinStepCount() *int32 {
	return s.MinStepCount
}

func (s *CreateMemoryStoreRequestBodySourceResource) GetServiceNames() []*string {
	return s.ServiceNames
}

func (s *CreateMemoryStoreRequestBodySourceResource) SetAgentIds(v []*string) *CreateMemoryStoreRequestBodySourceResource {
	s.AgentIds = v
	return s
}

func (s *CreateMemoryStoreRequestBodySourceResource) SetAgentNames(v []*string) *CreateMemoryStoreRequestBodySourceResource {
	s.AgentNames = v
	return s
}

func (s *CreateMemoryStoreRequestBodySourceResource) SetAgentSpace(v string) *CreateMemoryStoreRequestBodySourceResource {
	s.AgentSpace = &v
	return s
}

func (s *CreateMemoryStoreRequestBodySourceResource) SetBeginTime(v string) *CreateMemoryStoreRequestBodySourceResource {
	s.BeginTime = &v
	return s
}

func (s *CreateMemoryStoreRequestBodySourceResource) SetMinStepCount(v int32) *CreateMemoryStoreRequestBodySourceResource {
	s.MinStepCount = &v
	return s
}

func (s *CreateMemoryStoreRequestBodySourceResource) SetServiceNames(v []*string) *CreateMemoryStoreRequestBodySourceResource {
	s.ServiceNames = v
	return s
}

func (s *CreateMemoryStoreRequestBodySourceResource) Validate() error {
	return dara.Validate(s)
}
