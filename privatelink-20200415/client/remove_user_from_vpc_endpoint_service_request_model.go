// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveUserFromVpcEndpointServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *RemoveUserFromVpcEndpointServiceRequest
	GetClientToken() *string
	SetDryRun(v bool) *RemoveUserFromVpcEndpointServiceRequest
	GetDryRun() *bool
	SetRegionId(v string) *RemoveUserFromVpcEndpointServiceRequest
	GetRegionId() *string
	SetServiceId(v string) *RemoveUserFromVpcEndpointServiceRequest
	GetServiceId() *string
	SetUserARN(v string) *RemoveUserFromVpcEndpointServiceRequest
	GetUserARN() *string
	SetUserId(v int64) *RemoveUserFromVpcEndpointServiceRequest
	GetUserId() *int64
}

type RemoveUserFromVpcEndpointServiceRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must make sure that the value is unique among different requests. **ClientToken*	- supports only ASCII characters.
	//
	// example:
	//
	// 0c593ea1-3bea-11e9-b96b-88e9fe637760
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run for the request. Valid values:
	//
	// - **true**: The system performs a dry run without removing the user from the service whitelist. The system checks whether your AccessKey pair is valid, whether the Resource Access Management (RAM) user has the required authorization, and whether the required parameters are specified. If the request fails the dry run, the system returns the corresponding error. If the request passes the dry run, the system returns the `DryRunOperation` error code.
	//
	// - **false*	- (default): The system sends a normal request. If the request passes the dry run, the system returns a 2xx HTTP status code and removes the user from the service whitelist.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The region ID of the service whitelist to be removed. You can invoke the [DescribeRegions](https://help.aliyun.com/document_detail/120468.html) operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// eu-west-1
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The ID of the endpoint service.
	//
	// This parameter is required.
	//
	// example:
	//
	// epsrv-hp3vpx8yqxblby3i****
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
	// The service whitelist in ARN format. Valid values:
	//
	// - *
	//
	// - acs:ram:*:<Alibaba Cloud account UID>:*
	//
	// Specify either UserARN or UserId. UserARN is recommended.
	//
	// Note: If you enter an Alibaba Cloud account UID for UserARN, the system automatically converts it to the ARN format. For example, if you enter 1234567890, the system automatically converts it to acs:ram:*:1234567890:*.
	//
	// Note: If you specify both UserId and UserARN, they must be semantically consistent. For example, if UserId is set to 1234567890 and UserARN is also specified, UserARN must be acs:ram:*:1234567890:	- or 1234567890.
	//
	// example:
	//
	// acs:ram:*:1234567890:*
	UserARN *string `json:"UserARN,omitempty" xml:"UserARN,omitempty"`
	// The service whitelist in UID format. Enter the UID of the Alibaba Cloud account from which you want to revoke authorization.
	//
	// Specify either UserARN or UserId. UserARN is recommended.
	//
	// Note: If you specify both UserId and UserARN, they must be semantically consistent. For example, if UserId is set to 1234567890 and UserARN is also specified, UserARN must be acs:ram:*:1234567890:	- or 1234567890.
	//
	// example:
	//
	// 12345678
	UserId *int64 `json:"UserId,omitempty" xml:"UserId,omitempty"`
}

func (s RemoveUserFromVpcEndpointServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveUserFromVpcEndpointServiceRequest) GoString() string {
	return s.String()
}

func (s *RemoveUserFromVpcEndpointServiceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RemoveUserFromVpcEndpointServiceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RemoveUserFromVpcEndpointServiceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RemoveUserFromVpcEndpointServiceRequest) GetServiceId() *string {
	return s.ServiceId
}

func (s *RemoveUserFromVpcEndpointServiceRequest) GetUserARN() *string {
	return s.UserARN
}

func (s *RemoveUserFromVpcEndpointServiceRequest) GetUserId() *int64 {
	return s.UserId
}

func (s *RemoveUserFromVpcEndpointServiceRequest) SetClientToken(v string) *RemoveUserFromVpcEndpointServiceRequest {
	s.ClientToken = &v
	return s
}

func (s *RemoveUserFromVpcEndpointServiceRequest) SetDryRun(v bool) *RemoveUserFromVpcEndpointServiceRequest {
	s.DryRun = &v
	return s
}

func (s *RemoveUserFromVpcEndpointServiceRequest) SetRegionId(v string) *RemoveUserFromVpcEndpointServiceRequest {
	s.RegionId = &v
	return s
}

func (s *RemoveUserFromVpcEndpointServiceRequest) SetServiceId(v string) *RemoveUserFromVpcEndpointServiceRequest {
	s.ServiceId = &v
	return s
}

func (s *RemoveUserFromVpcEndpointServiceRequest) SetUserARN(v string) *RemoveUserFromVpcEndpointServiceRequest {
	s.UserARN = &v
	return s
}

func (s *RemoveUserFromVpcEndpointServiceRequest) SetUserId(v int64) *RemoveUserFromVpcEndpointServiceRequest {
	s.UserId = &v
	return s
}

func (s *RemoveUserFromVpcEndpointServiceRequest) Validate() error {
	return dara.Validate(s)
}
