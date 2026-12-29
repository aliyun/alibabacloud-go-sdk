// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefundInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *RefundInstanceRequest
	GetDryRun() *bool
	SetInstanceId(v string) *RefundInstanceRequest
	GetInstanceId() *string
}

type RefundInstanceRequest struct {
	// Specifies whether to perform a dry run. Valid values:
	//
	// - true: sends a check request and does not create an instance. The check items include whether required parameters are specified, the request format, business limits, and ECS inventory. If the check fails, the corresponding error is returned. If the check succeeds, the DryRunOperation error code is returned.
	//
	// - false: sends a normal request and creates the instance directly after the check succeeds. Default value: false.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID. You must first purchase a subscription instance in the console and then call ListInstances to obtain the instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cas-ivauto-hqito6
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s RefundInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s RefundInstanceRequest) GoString() string {
	return s.String()
}

func (s *RefundInstanceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RefundInstanceRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *RefundInstanceRequest) SetDryRun(v bool) *RefundInstanceRequest {
	s.DryRun = &v
	return s
}

func (s *RefundInstanceRequest) SetInstanceId(v string) *RefundInstanceRequest {
	s.InstanceId = &v
	return s
}

func (s *RefundInstanceRequest) Validate() error {
	return dara.Validate(s)
}
