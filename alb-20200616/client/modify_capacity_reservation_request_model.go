// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCapacityReservationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyCapacityReservationRequest
	GetClientToken() *string
	SetDryRun(v bool) *ModifyCapacityReservationRequest
	GetDryRun() *bool
	SetLoadBalancerId(v string) *ModifyCapacityReservationRequest
	GetLoadBalancerId() *string
	SetMinimumLoadBalancerCapacity(v *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) *ModifyCapacityReservationRequest
	GetMinimumLoadBalancerCapacity() *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity
	SetResetCapacityReservation(v bool) *ModifyCapacityReservationRequest
	GetResetCapacityReservation() *bool
}

type ModifyCapacityReservationRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// > If you do not specify this parameter, the system uses the RequestId of the API request as the ClientToken. The RequestId may be different for each API request.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF3898
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - **true**: Sends a dry run request without reserving resources. The system checks required parameters, request format, and service limits. If the check fails, the corresponding error is returned. If the check succeeds, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): Sends a normal request. After the check succeeds, an HTTP 2xx status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The instance ID of the Application Load Balancing instance. Before you configure a capacity reservation, the instance must have at least one listener in the Running state.
	//
	// This parameter is required.
	//
	// example:
	//
	// alb-iv9gj3spak6fbj****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The minimum reserved load balancing capacity.
	MinimumLoadBalancerCapacity *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity `json:"MinimumLoadBalancerCapacity,omitempty" xml:"MinimumLoadBalancerCapacity,omitempty" type:"Struct"`
	// Specifies whether to cancel the capacity reservation. Valid values:
	//
	// 	- **true**: Cancels the capacity reservation.
	//
	// 	- **false*	- (default): Does not cancel the capacity reservation. You do not need to specify this parameter when you create or modify a capacity reservation.
	//
	// example:
	//
	// false
	ResetCapacityReservation *bool `json:"ResetCapacityReservation,omitempty" xml:"ResetCapacityReservation,omitempty"`
}

func (s ModifyCapacityReservationRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCapacityReservationRequest) GoString() string {
	return s.String()
}

func (s *ModifyCapacityReservationRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyCapacityReservationRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyCapacityReservationRequest) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *ModifyCapacityReservationRequest) GetMinimumLoadBalancerCapacity() *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity {
	return s.MinimumLoadBalancerCapacity
}

func (s *ModifyCapacityReservationRequest) GetResetCapacityReservation() *bool {
	return s.ResetCapacityReservation
}

func (s *ModifyCapacityReservationRequest) SetClientToken(v string) *ModifyCapacityReservationRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyCapacityReservationRequest) SetDryRun(v bool) *ModifyCapacityReservationRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyCapacityReservationRequest) SetLoadBalancerId(v string) *ModifyCapacityReservationRequest {
	s.LoadBalancerId = &v
	return s
}

func (s *ModifyCapacityReservationRequest) SetMinimumLoadBalancerCapacity(v *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) *ModifyCapacityReservationRequest {
	s.MinimumLoadBalancerCapacity = v
	return s
}

func (s *ModifyCapacityReservationRequest) SetResetCapacityReservation(v bool) *ModifyCapacityReservationRequest {
	s.ResetCapacityReservation = &v
	return s
}

func (s *ModifyCapacityReservationRequest) Validate() error {
	if s.MinimumLoadBalancerCapacity != nil {
		if err := s.MinimumLoadBalancerCapacity.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ModifyCapacityReservationRequestMinimumLoadBalancerCapacity struct {
	// The number of LCUs reserved per hour.
	//
	// example:
	//
	// 100
	CapacityUnits *int32 `json:"CapacityUnits,omitempty" xml:"CapacityUnits,omitempty"`
}

func (s ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) String() string {
	return dara.Prettify(s)
}

func (s ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) GoString() string {
	return s.String()
}

func (s *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) GetCapacityUnits() *int32 {
	return s.CapacityUnits
}

func (s *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) SetCapacityUnits(v int32) *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity {
	s.CapacityUnits = &v
	return s
}

func (s *ModifyCapacityReservationRequestMinimumLoadBalancerCapacity) Validate() error {
	return dara.Validate(s)
}
