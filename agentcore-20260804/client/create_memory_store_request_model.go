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
	// The client request token.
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
	// Saves long-term user preferences
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The encryption mode selected when creating the memory store. If encryption is omitted, the default value is NONE, which means Key Management Service (KMS) encryption is not enabled for the memory store.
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

func (s *CreateMemoryStoreRequestBody) Validate() error {
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateMemoryStoreRequestBodyEncryption struct {
	// Required for the CUSTOMER_MANAGED mode. Specify a stable KMS key ID that belongs to the same account and region and has been authorized.
	//
	// example:
	//
	// key-example
	KeyId *string `json:"keyId,omitempty" xml:"keyId,omitempty"`
	// The encryption mode. This parameter is required when encryption is specified. NONE indicates that resource-level KMS encryption is not enabled. Memory V2 also supports PLATFORM_MANAGED and CUSTOMER_MANAGED. The available modes depend on the workspace and deployment capabilities.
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
