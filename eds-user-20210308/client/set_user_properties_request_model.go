// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetUserPropertiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *SetUserPropertiesRequest
	GetBusinessChannel() *string
	SetProperties(v []*SetUserPropertiesRequestProperties) *SetUserPropertiesRequest
	GetProperties() []*SetUserPropertiesRequestProperties
	SetUserId(v int64) *SetUserPropertiesRequest
	GetUserId() *int64
	SetUserName(v string) *SetUserPropertiesRequest
	GetUserName() *string
}

type SetUserPropertiesRequest struct {
	// The channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of custom user properties to set.
	Properties []*SetUserPropertiesRequestProperties `json:"Properties,omitempty" xml:"Properties,omitempty" type:"Repeated"`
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

func (s SetUserPropertiesRequest) String() string {
	return dara.Prettify(s)
}

func (s SetUserPropertiesRequest) GoString() string {
	return s.String()
}

func (s *SetUserPropertiesRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *SetUserPropertiesRequest) GetProperties() []*SetUserPropertiesRequestProperties {
	return s.Properties
}

func (s *SetUserPropertiesRequest) GetUserId() *int64 {
	return s.UserId
}

func (s *SetUserPropertiesRequest) GetUserName() *string {
	return s.UserName
}

func (s *SetUserPropertiesRequest) SetBusinessChannel(v string) *SetUserPropertiesRequest {
	s.BusinessChannel = &v
	return s
}

func (s *SetUserPropertiesRequest) SetProperties(v []*SetUserPropertiesRequestProperties) *SetUserPropertiesRequest {
	s.Properties = v
	return s
}

func (s *SetUserPropertiesRequest) SetUserId(v int64) *SetUserPropertiesRequest {
	s.UserId = &v
	return s
}

func (s *SetUserPropertiesRequest) SetUserName(v string) *SetUserPropertiesRequest {
	s.UserName = &v
	return s
}

func (s *SetUserPropertiesRequest) Validate() error {
	if s.Properties != nil {
		for _, item := range s.Properties {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SetUserPropertiesRequestProperties struct {
	// The name of the custom user property.
	//
	// example:
	//
	// department
	PropertyKey *string `json:"PropertyKey,omitempty" xml:"PropertyKey,omitempty"`
	// The value of the custom user property.
	//
	// example:
	//
	// A
	PropertyValue *string `json:"PropertyValue,omitempty" xml:"PropertyValue,omitempty"`
}

func (s SetUserPropertiesRequestProperties) String() string {
	return dara.Prettify(s)
}

func (s SetUserPropertiesRequestProperties) GoString() string {
	return s.String()
}

func (s *SetUserPropertiesRequestProperties) GetPropertyKey() *string {
	return s.PropertyKey
}

func (s *SetUserPropertiesRequestProperties) GetPropertyValue() *string {
	return s.PropertyValue
}

func (s *SetUserPropertiesRequestProperties) SetPropertyKey(v string) *SetUserPropertiesRequestProperties {
	s.PropertyKey = &v
	return s
}

func (s *SetUserPropertiesRequestProperties) SetPropertyValue(v string) *SetUserPropertiesRequestProperties {
	s.PropertyValue = &v
	return s
}

func (s *SetUserPropertiesRequestProperties) Validate() error {
	return dara.Validate(s)
}
