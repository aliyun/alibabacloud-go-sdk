// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyCertificateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *ApplyCertificateRequest
	GetDryRun() *bool
	SetInstanceId(v string) *ApplyCertificateRequest
	GetInstanceId() *string
}

type ApplyCertificateRequest struct {
	// Specifies whether to only precheck the request. Valid values:
	//
	// - true: sends a check request without creating an instance. The check items include whether the required parameters are specified, the request format, service limits, and ECS inventory. If the check fails, the corresponding error is returned. If the check succeeds, the DryRunOperation error code is returned.
	//
	// - false: sends a regular request. If the check succeeds, the instance is directly created.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the instance. You must first obtain an instance by subscribing to it in the Alibaba Cloud Management Console, and then invoke the UpdateInstance operation to ensure that all application information of the instance is updated and filled in before you can apply for a certificate by invoking the ApplyCertificate operation. <props="intl">You can subscribe to an instance in the [Digital Certificate Management Service console](https://common-buy-intl.alibabacloud.com/?commodityCode=cas_intl).
	//
	// <props="china">You can subscribe to an instance in the [Digital Certificate Management Service console](https://common-buy.aliyun.com/?commodityCode=cas_dv_public_cn).
	//
	// This parameter is required.
	//
	// example:
	//
	// cas_dv-cn-rp643r82d0i1
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s ApplyCertificateRequest) String() string {
	return dara.Prettify(s)
}

func (s ApplyCertificateRequest) GoString() string {
	return s.String()
}

func (s *ApplyCertificateRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ApplyCertificateRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ApplyCertificateRequest) SetDryRun(v bool) *ApplyCertificateRequest {
	s.DryRun = &v
	return s
}

func (s *ApplyCertificateRequest) SetInstanceId(v string) *ApplyCertificateRequest {
	s.InstanceId = &v
	return s
}

func (s *ApplyCertificateRequest) Validate() error {
	return dara.Validate(s)
}
