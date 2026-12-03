// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyOfficeSiteSecurityProtectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyOfficeSiteSecurityProtectionResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyOfficeSiteSecurityProtectionResponseBody
	GetSuccess() *bool
}

type ModifyOfficeSiteSecurityProtectionResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation is successful. Valid values:
	//
	// - true: The operation is successful.
	//
	// - false: The operation fails.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyOfficeSiteSecurityProtectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyOfficeSiteSecurityProtectionResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyOfficeSiteSecurityProtectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyOfficeSiteSecurityProtectionResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyOfficeSiteSecurityProtectionResponseBody) SetRequestId(v string) *ModifyOfficeSiteSecurityProtectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionResponseBody) SetSuccess(v bool) *ModifyOfficeSiteSecurityProtectionResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyOfficeSiteSecurityProtectionResponseBody) Validate() error {
	return dara.Validate(s)
}
