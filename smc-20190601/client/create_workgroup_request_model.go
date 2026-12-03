// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkgroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateWorkgroupRequest
	GetClientToken() *string
	SetDescription(v string) *CreateWorkgroupRequest
	GetDescription() *string
	SetName(v string) *CreateWorkgroupRequest
	GetName() *string
	SetOwnerId(v int64) *CreateWorkgroupRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *CreateWorkgroupRequest
	GetResourceOwnerAccount() *string
	SetTag(v []*CreateWorkgroupRequestTag) *CreateWorkgroupRequest
	GetTag() []*CreateWorkgroupRequestTag
}

type CreateWorkgroupRequest struct {
	// Ensures the idempotence of the request. You can generate a value of up to 64 ASCII characters on the client and assign the value to ClientToken to ensure the idempotence of retried requests. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the workgroup. The description must be 2 to 256 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the workgroup. The name must meet the following requirements:
	//
	// - The workgroup name must be unique.
	//
	// - The name must be 2 to 64 characters in length, and can contain letters, digits, half-width colons (:), periods (.), underscores (_), and hyphens (-). It must start with a letter or a Chinese character and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// testWorkgroupName
	Name                 *string `json:"Name,omitempty" xml:"Name,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	// The tags. Array length: 1 to 20. If the array contains multiple tag objects, the tag keys must be unique.
	Tag []*CreateWorkgroupRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateWorkgroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkgroupRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkgroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateWorkgroupRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateWorkgroupRequest) GetName() *string {
	return s.Name
}

func (s *CreateWorkgroupRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateWorkgroupRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateWorkgroupRequest) GetTag() []*CreateWorkgroupRequestTag {
	return s.Tag
}

func (s *CreateWorkgroupRequest) SetClientToken(v string) *CreateWorkgroupRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateWorkgroupRequest) SetDescription(v string) *CreateWorkgroupRequest {
	s.Description = &v
	return s
}

func (s *CreateWorkgroupRequest) SetName(v string) *CreateWorkgroupRequest {
	s.Name = &v
	return s
}

func (s *CreateWorkgroupRequest) SetOwnerId(v int64) *CreateWorkgroupRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateWorkgroupRequest) SetResourceOwnerAccount(v string) *CreateWorkgroupRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateWorkgroupRequest) SetTag(v []*CreateWorkgroupRequestTag) *CreateWorkgroupRequest {
	s.Tag = v
	return s
}

func (s *CreateWorkgroupRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateWorkgroupRequestTag struct {
	// The tag key of the workgroup. The tag key can be up to 128 characters in length. If you specify this parameter, it cannot be an empty string. It cannot start with `aliyun` or `acs:` and cannot contain `http://` or `https://`.
	//
	// example:
	//
	// TestKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value of the workgroup. The tag value can be up to 128 characters in length. If you specify this parameter, it can be an empty string but cannot contain `http://` or `https://`.
	//
	// example:
	//
	// TestValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateWorkgroupRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkgroupRequestTag) GoString() string {
	return s.String()
}

func (s *CreateWorkgroupRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateWorkgroupRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateWorkgroupRequestTag) SetKey(v string) *CreateWorkgroupRequestTag {
	s.Key = &v
	return s
}

func (s *CreateWorkgroupRequestTag) SetValue(v string) *CreateWorkgroupRequestTag {
	s.Value = &v
	return s
}

func (s *CreateWorkgroupRequestTag) Validate() error {
	return dara.Validate(s)
}
