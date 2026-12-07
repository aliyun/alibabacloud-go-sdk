// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteUserPropertiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *BatchDeleteUserPropertiesRequest
	GetBusinessChannel() *string
	SetProperties(v []*BatchDeleteUserPropertiesRequestProperties) *BatchDeleteUserPropertiesRequest
	GetProperties() []*BatchDeleteUserPropertiesRequestProperties
	SetUsers(v []*BatchDeleteUserPropertiesRequestUsers) *BatchDeleteUserPropertiesRequest
	GetUsers() []*BatchDeleteUserPropertiesRequestUsers
}

type BatchDeleteUserPropertiesRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of custom property values to remove.
	//
	// This parameter is required.
	Properties []*BatchDeleteUserPropertiesRequestProperties `json:"Properties,omitempty" xml:"Properties,omitempty" type:"Repeated"`
	// The list of target users.
	//
	// This parameter is required.
	Users []*BatchDeleteUserPropertiesRequestUsers `json:"Users,omitempty" xml:"Users,omitempty" type:"Repeated"`
}

func (s BatchDeleteUserPropertiesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteUserPropertiesRequest) GoString() string {
	return s.String()
}

func (s *BatchDeleteUserPropertiesRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *BatchDeleteUserPropertiesRequest) GetProperties() []*BatchDeleteUserPropertiesRequestProperties {
	return s.Properties
}

func (s *BatchDeleteUserPropertiesRequest) GetUsers() []*BatchDeleteUserPropertiesRequestUsers {
	return s.Users
}

func (s *BatchDeleteUserPropertiesRequest) SetBusinessChannel(v string) *BatchDeleteUserPropertiesRequest {
	s.BusinessChannel = &v
	return s
}

func (s *BatchDeleteUserPropertiesRequest) SetProperties(v []*BatchDeleteUserPropertiesRequestProperties) *BatchDeleteUserPropertiesRequest {
	s.Properties = v
	return s
}

func (s *BatchDeleteUserPropertiesRequest) SetUsers(v []*BatchDeleteUserPropertiesRequestUsers) *BatchDeleteUserPropertiesRequest {
	s.Users = v
	return s
}

func (s *BatchDeleteUserPropertiesRequest) Validate() error {
	if s.Properties != nil {
		for _, item := range s.Properties {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Users != nil {
		for _, item := range s.Users {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type BatchDeleteUserPropertiesRequestProperties struct {
	// The ID of the custom property.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30
	PropertyId *int64 `json:"PropertyId,omitempty" xml:"PropertyId,omitempty"`
	// The ID of the custom property value.
	//
	// This parameter is required.
	//
	// example:
	//
	// 42
	PropertyValueId *int64 `json:"PropertyValueId,omitempty" xml:"PropertyValueId,omitempty"`
}

func (s BatchDeleteUserPropertiesRequestProperties) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteUserPropertiesRequestProperties) GoString() string {
	return s.String()
}

func (s *BatchDeleteUserPropertiesRequestProperties) GetPropertyId() *int64 {
	return s.PropertyId
}

func (s *BatchDeleteUserPropertiesRequestProperties) GetPropertyValueId() *int64 {
	return s.PropertyValueId
}

func (s *BatchDeleteUserPropertiesRequestProperties) SetPropertyId(v int64) *BatchDeleteUserPropertiesRequestProperties {
	s.PropertyId = &v
	return s
}

func (s *BatchDeleteUserPropertiesRequestProperties) SetPropertyValueId(v int64) *BatchDeleteUserPropertiesRequestProperties {
	s.PropertyValueId = &v
	return s
}

func (s *BatchDeleteUserPropertiesRequestProperties) Validate() error {
	return dara.Validate(s)
}

type BatchDeleteUserPropertiesRequestUsers struct {
	// The ID of the user.
	//
	// This parameter is required.
	//
	// example:
	//
	// 111****
	UserId *int64 `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The username.
	//
	// This parameter is required.
	//
	// example:
	//
	// alice
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s BatchDeleteUserPropertiesRequestUsers) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteUserPropertiesRequestUsers) GoString() string {
	return s.String()
}

func (s *BatchDeleteUserPropertiesRequestUsers) GetUserId() *int64 {
	return s.UserId
}

func (s *BatchDeleteUserPropertiesRequestUsers) GetUserName() *string {
	return s.UserName
}

func (s *BatchDeleteUserPropertiesRequestUsers) SetUserId(v int64) *BatchDeleteUserPropertiesRequestUsers {
	s.UserId = &v
	return s
}

func (s *BatchDeleteUserPropertiesRequestUsers) SetUserName(v string) *BatchDeleteUserPropertiesRequestUsers {
	s.UserName = &v
	return s
}

func (s *BatchDeleteUserPropertiesRequestUsers) Validate() error {
	return dara.Validate(s)
}
