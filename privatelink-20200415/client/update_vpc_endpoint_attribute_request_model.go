// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateVpcEndpointAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressIpVersion(v string) *UpdateVpcEndpointAttributeRequest
	GetAddressIpVersion() *string
	SetClientToken(v string) *UpdateVpcEndpointAttributeRequest
	GetClientToken() *string
	SetCrossRegionBandwidth(v int32) *UpdateVpcEndpointAttributeRequest
	GetCrossRegionBandwidth() *int32
	SetDryRun(v bool) *UpdateVpcEndpointAttributeRequest
	GetDryRun() *bool
	SetEndpointDescription(v string) *UpdateVpcEndpointAttributeRequest
	GetEndpointDescription() *string
	SetEndpointId(v string) *UpdateVpcEndpointAttributeRequest
	GetEndpointId() *string
	SetEndpointName(v string) *UpdateVpcEndpointAttributeRequest
	GetEndpointName() *string
	SetLinkType(v string) *UpdateVpcEndpointAttributeRequest
	GetLinkType() *string
	SetPolicyDocument(v string) *UpdateVpcEndpointAttributeRequest
	GetPolicyDocument() *string
	SetRegionId(v string) *UpdateVpcEndpointAttributeRequest
	GetRegionId() *string
	SetResetPolicy(v bool) *UpdateVpcEndpointAttributeRequest
	GetResetPolicy() *bool
	SetZoneAffinityEnabled(v bool) *UpdateVpcEndpointAttributeRequest
	GetZoneAffinityEnabled() *bool
}

type UpdateVpcEndpointAttributeRequest struct {
	// The IP version. Valid values:
	//
	// - **IPv4**: IPv4.
	//
	// - **DualStack**: dual-stack.
	//
	// > To use dual-stack endpoints, both the associated endpoint service and the VPC where the endpoint resides must support dual-stack.
	//
	// example:
	//
	// IPv4
	AddressIpVersion *string `json:"AddressIpVersion,omitempty" xml:"AddressIpVersion,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must make sure that it is unique among different requests. The **ClientToken*	- parameter can contain only ASCII characters.
	//
	// example:
	//
	// 0ED8D006-F706-4D23-88ED-E11ED28DCAC0
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cross-region bandwidth. This parameter is required only when the endpoint and the endpoint service are in different regions. Unit: Mbit/s. Valid values:
	//
	// - **Minimum value**: 100.
	//
	// - **Maximum value**: limited by the quota of the current account. For more information, see [Quotas and limits](https://www.alibabacloud.com/help/en/privatelink/quotas-and-limits).
	//
	// > To specify this parameter, make sure that you are operating on a cross-region endpoint.
	//
	// example:
	//
	// 1000
	CrossRegionBandwidth *int32 `json:"CrossRegionBandwidth,omitempty" xml:"CrossRegionBandwidth,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: performs a dry run and does not update the properties of the endpoint. The system checks whether the required parameters are specified, the request format is valid, and the service limits are met. If the request fails the dry run, an error message is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the dry run, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The description of the endpoint.
	//
	// The description must be 2 to 256 characters in length and cannot start with `http://` or `https://`.
	//
	// example:
	//
	// This is my Endpoint.
	EndpointDescription *string `json:"EndpointDescription,omitempty" xml:"EndpointDescription,omitempty"`
	// The ID of the endpoint that you want to update.
	//
	// This parameter is required.
	//
	// example:
	//
	// ep-hp33b2e43fays7s8****
	EndpointId *string `json:"EndpointId,omitempty" xml:"EndpointId,omitempty"`
	// The name of the endpoint. The name must be 2 to 128 characters in length, start with a letter or a Chinese character, and can contain digits, hyphens (-), and underscores (_).
	//
	// example:
	//
	// test
	EndpointName *string `json:"EndpointName,omitempty" xml:"EndpointName,omitempty"`
	// The link type for the cross-region bandwidth of the endpoint. This parameter takes effect only for cross-region endpoints. If this parameter is not specified, the default value is Gold. Valid values:
	//
	// - Platinum: Platinum.
	//
	// - Gold: Gold.
	//
	// If you need other link types, contact your account manager.
	//
	// example:
	//
	// Gold
	LinkType *string `json:"LinkType,omitempty" xml:"LinkType,omitempty"`
	// The Resource Access Management (RAM) access policy. For more information about access policy definitions, see [Basic elements of access policies](https://help.aliyun.com/document_detail/93738.html).
	//
	// example:
	//
	// {
	//
	//   "Version": "1",
	//
	//   "Statement": [
	//
	//     {
	//
	//       "Effect": "Allow",
	//
	//       "Action": [
	//
	//         "oss:List*",
	//
	//         "oss:PutObject",
	//
	//         "oss:GetObject"
	//
	//       ],
	//
	//       "Resource": [
	//
	//         "acs:oss:oss-*:*:pvl-policy-test/policy-test.txt"
	//
	//       ],
	//
	//       "Principal": {
	//
	//         "RAM": [
	//
	//           "acs:ram::14199xxxxxx:*"
	//
	//         ]
	//
	//       }
	//
	//     }
	//
	//   ]
	//
	// }
	PolicyDocument *string `json:"PolicyDocument,omitempty" xml:"PolicyDocument,omitempty"`
	// The region ID of the endpoint that you want to update. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/120468.html) operation to query region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// eu-west-1
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// Resets the policy to the default policy.
	//
	// example:
	//
	// true
	ResetPolicy *bool `json:"ResetPolicy,omitempty" xml:"ResetPolicy,omitempty"`
	// Specifies whether to support nearest access resolution for the endpoint domain name of the connected service. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	ZoneAffinityEnabled *bool `json:"ZoneAffinityEnabled,omitempty" xml:"ZoneAffinityEnabled,omitempty"`
}

func (s UpdateVpcEndpointAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateVpcEndpointAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateVpcEndpointAttributeRequest) GetAddressIpVersion() *string {
	return s.AddressIpVersion
}

func (s *UpdateVpcEndpointAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateVpcEndpointAttributeRequest) GetCrossRegionBandwidth() *int32 {
	return s.CrossRegionBandwidth
}

func (s *UpdateVpcEndpointAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateVpcEndpointAttributeRequest) GetEndpointDescription() *string {
	return s.EndpointDescription
}

func (s *UpdateVpcEndpointAttributeRequest) GetEndpointId() *string {
	return s.EndpointId
}

func (s *UpdateVpcEndpointAttributeRequest) GetEndpointName() *string {
	return s.EndpointName
}

func (s *UpdateVpcEndpointAttributeRequest) GetLinkType() *string {
	return s.LinkType
}

func (s *UpdateVpcEndpointAttributeRequest) GetPolicyDocument() *string {
	return s.PolicyDocument
}

func (s *UpdateVpcEndpointAttributeRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateVpcEndpointAttributeRequest) GetResetPolicy() *bool {
	return s.ResetPolicy
}

func (s *UpdateVpcEndpointAttributeRequest) GetZoneAffinityEnabled() *bool {
	return s.ZoneAffinityEnabled
}

func (s *UpdateVpcEndpointAttributeRequest) SetAddressIpVersion(v string) *UpdateVpcEndpointAttributeRequest {
	s.AddressIpVersion = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetClientToken(v string) *UpdateVpcEndpointAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetCrossRegionBandwidth(v int32) *UpdateVpcEndpointAttributeRequest {
	s.CrossRegionBandwidth = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetDryRun(v bool) *UpdateVpcEndpointAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetEndpointDescription(v string) *UpdateVpcEndpointAttributeRequest {
	s.EndpointDescription = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetEndpointId(v string) *UpdateVpcEndpointAttributeRequest {
	s.EndpointId = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetEndpointName(v string) *UpdateVpcEndpointAttributeRequest {
	s.EndpointName = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetLinkType(v string) *UpdateVpcEndpointAttributeRequest {
	s.LinkType = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetPolicyDocument(v string) *UpdateVpcEndpointAttributeRequest {
	s.PolicyDocument = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetRegionId(v string) *UpdateVpcEndpointAttributeRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetResetPolicy(v bool) *UpdateVpcEndpointAttributeRequest {
	s.ResetPolicy = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) SetZoneAffinityEnabled(v bool) *UpdateVpcEndpointAttributeRequest {
	s.ZoneAffinityEnabled = &v
	return s
}

func (s *UpdateVpcEndpointAttributeRequest) Validate() error {
	return dara.Validate(s)
}
