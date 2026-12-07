// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSetUserPropertiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *BatchSetUserPropertiesRequest
	GetBusinessChannel() *string
	SetProperties(v []*BatchSetUserPropertiesRequestProperties) *BatchSetUserPropertiesRequest
	GetProperties() []*BatchSetUserPropertiesRequestProperties
	SetUsers(v []*BatchSetUserPropertiesRequestUsers) *BatchSetUserPropertiesRequest
	GetUsers() []*BatchSetUserPropertiesRequestUsers
}

type BatchSetUserPropertiesRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of custom user properties to set.
	//
	// This parameter is required.
	Properties []*BatchSetUserPropertiesRequestProperties `json:"Properties,omitempty" xml:"Properties,omitempty" type:"Repeated"`
	// The list of target users.
	//
	// This parameter is required.
	Users []*BatchSetUserPropertiesRequestUsers `json:"Users,omitempty" xml:"Users,omitempty" type:"Repeated"`
}

func (s BatchSetUserPropertiesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchSetUserPropertiesRequest) GoString() string {
	return s.String()
}

func (s *BatchSetUserPropertiesRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *BatchSetUserPropertiesRequest) GetProperties() []*BatchSetUserPropertiesRequestProperties {
	return s.Properties
}

func (s *BatchSetUserPropertiesRequest) GetUsers() []*BatchSetUserPropertiesRequestUsers {
	return s.Users
}

func (s *BatchSetUserPropertiesRequest) SetBusinessChannel(v string) *BatchSetUserPropertiesRequest {
	s.BusinessChannel = &v
	return s
}

func (s *BatchSetUserPropertiesRequest) SetProperties(v []*BatchSetUserPropertiesRequestProperties) *BatchSetUserPropertiesRequest {
	s.Properties = v
	return s
}

func (s *BatchSetUserPropertiesRequest) SetUsers(v []*BatchSetUserPropertiesRequestUsers) *BatchSetUserPropertiesRequest {
	s.Users = v
	return s
}

func (s *BatchSetUserPropertiesRequest) Validate() error {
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

type BatchSetUserPropertiesRequestProperties struct {
	// The name of the custom user property.
	//
	// This parameter is required.
	//
	// example:
	//
	// department
	PropertyKey *string `json:"PropertyKey,omitempty" xml:"PropertyKey,omitempty"`
	// The value of the custom user property.
	//
	// This parameter is required.
	//
	// example:
	//
	// A
	PropertyValue *string `json:"PropertyValue,omitempty" xml:"PropertyValue,omitempty"`
}

func (s BatchSetUserPropertiesRequestProperties) String() string {
	return dara.Prettify(s)
}

func (s BatchSetUserPropertiesRequestProperties) GoString() string {
	return s.String()
}

func (s *BatchSetUserPropertiesRequestProperties) GetPropertyKey() *string {
	return s.PropertyKey
}

func (s *BatchSetUserPropertiesRequestProperties) GetPropertyValue() *string {
	return s.PropertyValue
}

func (s *BatchSetUserPropertiesRequestProperties) SetPropertyKey(v string) *BatchSetUserPropertiesRequestProperties {
	s.PropertyKey = &v
	return s
}

func (s *BatchSetUserPropertiesRequestProperties) SetPropertyValue(v string) *BatchSetUserPropertiesRequestProperties {
	s.PropertyValue = &v
	return s
}

func (s *BatchSetUserPropertiesRequestProperties) Validate() error {
	return dara.Validate(s)
}

type BatchSetUserPropertiesRequestUsers struct {
	// The user ID.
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

func (s BatchSetUserPropertiesRequestUsers) String() string {
	return dara.Prettify(s)
}

func (s BatchSetUserPropertiesRequestUsers) GoString() string {
	return s.String()
}

func (s *BatchSetUserPropertiesRequestUsers) GetUserId() *int64 {
	return s.UserId
}

func (s *BatchSetUserPropertiesRequestUsers) GetUserName() *string {
	return s.UserName
}

func (s *BatchSetUserPropertiesRequestUsers) SetUserId(v int64) *BatchSetUserPropertiesRequestUsers {
	s.UserId = &v
	return s
}

func (s *BatchSetUserPropertiesRequestUsers) SetUserName(v string) *BatchSetUserPropertiesRequestUsers {
	s.UserName = &v
	return s
}

func (s *BatchSetUserPropertiesRequestUsers) Validate() error {
	return dara.Validate(s)
}
