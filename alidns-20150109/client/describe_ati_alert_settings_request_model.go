// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAtiAlertSettingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DescribeAtiAlertSettingsRequest
	GetClientToken() *string
}

type DescribeAtiAlertSettingsRequest struct {
	// Ensures the idempotence of the request. You can generate the value on your client to ensure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cC.....
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
}

func (s DescribeAtiAlertSettingsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAtiAlertSettingsRequest) GoString() string {
	return s.String()
}

func (s *DescribeAtiAlertSettingsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DescribeAtiAlertSettingsRequest) SetClientToken(v string) *DescribeAtiAlertSettingsRequest {
	s.ClientToken = &v
	return s
}

func (s *DescribeAtiAlertSettingsRequest) Validate() error {
	return dara.Validate(s)
}
