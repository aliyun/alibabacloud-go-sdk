// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLogicalModelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBillingMode(v string) *UpdateLogicalModelRequest
	GetBillingMode() *string
	SetCallStrategy(v string) *UpdateLogicalModelRequest
	GetCallStrategy() *string
	SetCredit(v *UpdateLogicalModelRequestCredit) *UpdateLogicalModelRequest
	GetCredit() *UpdateLogicalModelRequestCredit
	SetFallbackTargets(v []*UpdateLogicalModelRequestFallbackTargets) *UpdateLogicalModelRequest
	GetFallbackTargets() []*UpdateLogicalModelRequestFallbackTargets
	SetName(v string) *UpdateLogicalModelRequest
	GetName() *string
	SetResponseModel(v string) *UpdateLogicalModelRequest
	GetResponseModel() *string
	SetRoutingPolicy(v string) *UpdateLogicalModelRequest
	GetRoutingPolicy() *string
	SetSlots(v *UpdateLogicalModelRequestSlots) *UpdateLogicalModelRequest
	GetSlots() *UpdateLogicalModelRequestSlots
	SetTargets(v []*UpdateLogicalModelRequestTargets) *UpdateLogicalModelRequest
	GetTargets() []*UpdateLogicalModelRequestTargets
	SetConfirmationToken(v string) *UpdateLogicalModelRequest
	GetConfirmationToken() *string
	SetExpectedRevision(v int64) *UpdateLogicalModelRequest
	GetExpectedRevision() *int64
}

type UpdateLogicalModelRequest struct {
	// The billing basis for FinOps credits. Logical applies unified pricing based on the entry. Actual applies pricing based on the actual executed model. The default value for creation is Actual. If this parameter is omitted during an update, the original configuration is retained.
	//
	// example:
	//
	// Logical
	BillingMode *string `json:"billingMode,omitempty" xml:"billingMode,omitempty"`
	// The call strategy. This parameter is required for new Auto write requests. Valid values: balanced, cheap, fast, and quality. The new version uses only the basic call name. Do not submit this parameter for Mapping and Weighted. The server performs conditional validation.
	//
	// example:
	//
	// balanced
	CallStrategy *string `json:"callStrategy,omitempty" xml:"callStrategy,omitempty"`
	// The credit configuration. This parameter is provided only when billingMode is set to Logical. You must specify the credits per million tokens for input, output, and cache hits. Zero is allowed.
	Credit *UpdateLogicalModelRequestCredit `json:"credit,omitempty" xml:"credit,omitempty" type:"Struct"`
	// The ordered fallback targets. You can specify up to 5 targets. The targets are deduplicated by actual card ID. This parameter can be an empty array.
	//
	// This parameter is required.
	FallbackTargets []*UpdateLogicalModelRequestFallbackTargets `json:"fallbackTargets,omitempty" xml:"fallbackTargets,omitempty" type:"Repeated"`
	// The client logical call name. The name can be up to 256 bytes in UTF-8 encoding, must not contain spaces or slashes, and must not start with auto.
	//
	// This parameter is required.
	//
	// example:
	//
	// beta-chat
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The response model. Actual returns the public name of the actual model. Logical returns the entry name, including SSE.
	//
	// This parameter is required.
	//
	// example:
	//
	// Actual
	ResponseModel *string `json:"responseModel,omitempty" xml:"responseModel,omitempty"`
	// The routing policy. Valid values: Mapping, Weighted, and Auto. If you set this parameter to Auto, targets must be an empty array and slots is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// Weighted
	RoutingPolicy *string `json:"routingPolicy,omitempty" xml:"routingPolicy,omitempty"`
	// The slots. This parameter is submitted only for Auto. You can specify 1 to 3 source cards for each of the simple, standard, and complex slots. The three slots are globally deduplicated by modelCardId. Omit this parameter for Mapping and Weighted.
	Slots *UpdateLogicalModelRequestSlots `json:"slots,omitempty" xml:"slots,omitempty" type:"Struct"`
	// The primary targets. For Mapping, exactly one target is allowed. For Weighted, the sum of original relative weights must be greater than 0. For Auto, this must be an empty array.
	//
	// This parameter is required.
	Targets []*UpdateLogicalModelRequestTargets `json:"targets,omitempty" xml:"targets,omitempty" type:"Repeated"`
	// The confirmation token returned by the configuration update dry run. Pass this token as is when you submit the update.
	//
	// example:
	//
	// 6b8e7d61b3a94c7285cf0d9ee1a72c836b8e7d61b3a94c7285cf0d9ee1a72c83
	ConfirmationToken *string `json:"confirmationToken,omitempty" xml:"confirmationToken,omitempty"`
	// The expected configuration revision number. Use the revision returned by the most recent query or dry run.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ExpectedRevision *int64 `json:"expectedRevision,omitempty" xml:"expectedRevision,omitempty"`
}

func (s UpdateLogicalModelRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequest) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequest) GetBillingMode() *string {
	return s.BillingMode
}

func (s *UpdateLogicalModelRequest) GetCallStrategy() *string {
	return s.CallStrategy
}

func (s *UpdateLogicalModelRequest) GetCredit() *UpdateLogicalModelRequestCredit {
	return s.Credit
}

func (s *UpdateLogicalModelRequest) GetFallbackTargets() []*UpdateLogicalModelRequestFallbackTargets {
	return s.FallbackTargets
}

func (s *UpdateLogicalModelRequest) GetName() *string {
	return s.Name
}

func (s *UpdateLogicalModelRequest) GetResponseModel() *string {
	return s.ResponseModel
}

func (s *UpdateLogicalModelRequest) GetRoutingPolicy() *string {
	return s.RoutingPolicy
}

func (s *UpdateLogicalModelRequest) GetSlots() *UpdateLogicalModelRequestSlots {
	return s.Slots
}

func (s *UpdateLogicalModelRequest) GetTargets() []*UpdateLogicalModelRequestTargets {
	return s.Targets
}

func (s *UpdateLogicalModelRequest) GetConfirmationToken() *string {
	return s.ConfirmationToken
}

func (s *UpdateLogicalModelRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *UpdateLogicalModelRequest) SetBillingMode(v string) *UpdateLogicalModelRequest {
	s.BillingMode = &v
	return s
}

func (s *UpdateLogicalModelRequest) SetCallStrategy(v string) *UpdateLogicalModelRequest {
	s.CallStrategy = &v
	return s
}

func (s *UpdateLogicalModelRequest) SetCredit(v *UpdateLogicalModelRequestCredit) *UpdateLogicalModelRequest {
	s.Credit = v
	return s
}

func (s *UpdateLogicalModelRequest) SetFallbackTargets(v []*UpdateLogicalModelRequestFallbackTargets) *UpdateLogicalModelRequest {
	s.FallbackTargets = v
	return s
}

func (s *UpdateLogicalModelRequest) SetName(v string) *UpdateLogicalModelRequest {
	s.Name = &v
	return s
}

func (s *UpdateLogicalModelRequest) SetResponseModel(v string) *UpdateLogicalModelRequest {
	s.ResponseModel = &v
	return s
}

func (s *UpdateLogicalModelRequest) SetRoutingPolicy(v string) *UpdateLogicalModelRequest {
	s.RoutingPolicy = &v
	return s
}

func (s *UpdateLogicalModelRequest) SetSlots(v *UpdateLogicalModelRequestSlots) *UpdateLogicalModelRequest {
	s.Slots = v
	return s
}

func (s *UpdateLogicalModelRequest) SetTargets(v []*UpdateLogicalModelRequestTargets) *UpdateLogicalModelRequest {
	s.Targets = v
	return s
}

func (s *UpdateLogicalModelRequest) SetConfirmationToken(v string) *UpdateLogicalModelRequest {
	s.ConfirmationToken = &v
	return s
}

func (s *UpdateLogicalModelRequest) SetExpectedRevision(v int64) *UpdateLogicalModelRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *UpdateLogicalModelRequest) Validate() error {
	if s.Credit != nil {
		if err := s.Credit.Validate(); err != nil {
			return err
		}
	}
	if s.FallbackTargets != nil {
		for _, item := range s.FallbackTargets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Slots != nil {
		if err := s.Slots.Validate(); err != nil {
			return err
		}
	}
	if s.Targets != nil {
		for _, item := range s.Targets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateLogicalModelRequestCredit struct {
	// The unit price per million cache hit tokens, in credits. The value cannot be less than 0.
	//
	// example:
	//
	// 3
	CacheCost *float32 `json:"cacheCost,omitempty" xml:"cacheCost,omitempty"`
	// The unit price per million input tokens, in credits. Cached tokens are billed based on cacheCost. The value cannot be less than 0.
	//
	// example:
	//
	// 17
	InputCost *float32 `json:"inputCost,omitempty" xml:"inputCost,omitempty"`
	// The unit price per million output tokens, in credits. The value cannot be less than 0.
	//
	// example:
	//
	// 23
	OutputCost *float32 `json:"outputCost,omitempty" xml:"outputCost,omitempty"`
	// The pricing type. Valid values: fixed. This value indicates that credits are deducted based on a fixed unit price.
	//
	// example:
	//
	// fixed
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateLogicalModelRequestCredit) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestCredit) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestCredit) GetCacheCost() *float32 {
	return s.CacheCost
}

func (s *UpdateLogicalModelRequestCredit) GetInputCost() *float32 {
	return s.InputCost
}

func (s *UpdateLogicalModelRequestCredit) GetOutputCost() *float32 {
	return s.OutputCost
}

func (s *UpdateLogicalModelRequestCredit) GetType() *string {
	return s.Type
}

func (s *UpdateLogicalModelRequestCredit) SetCacheCost(v float32) *UpdateLogicalModelRequestCredit {
	s.CacheCost = &v
	return s
}

func (s *UpdateLogicalModelRequestCredit) SetInputCost(v float32) *UpdateLogicalModelRequestCredit {
	s.InputCost = &v
	return s
}

func (s *UpdateLogicalModelRequestCredit) SetOutputCost(v float32) *UpdateLogicalModelRequestCredit {
	s.OutputCost = &v
	return s
}

func (s *UpdateLogicalModelRequestCredit) SetType(v string) *UpdateLogicalModelRequestCredit {
	s.Type = &v
	return s
}

func (s *UpdateLogicalModelRequestCredit) Validate() error {
	return dara.Validate(s)
}

type UpdateLogicalModelRequestFallbackTargets struct {
	// The ID of the actual source card in the same instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
}

func (s UpdateLogicalModelRequestFallbackTargets) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestFallbackTargets) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestFallbackTargets) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *UpdateLogicalModelRequestFallbackTargets) SetModelCardId(v string) *UpdateLogicalModelRequestFallbackTargets {
	s.ModelCardId = &v
	return s
}

func (s *UpdateLogicalModelRequestFallbackTargets) Validate() error {
	return dara.Validate(s)
}

type UpdateLogicalModelRequestSlots struct {
	// The complex slot. You can specify 1 to 3 source cards. The three slots are globally deduplicated by modelCardId.
	//
	// This parameter is required.
	Complex []*UpdateLogicalModelRequestSlotsComplex `json:"complex,omitempty" xml:"complex,omitempty" type:"Repeated"`
	// The simple slot. You can specify 1 to 3 source cards. The three slots are globally deduplicated by modelCardId.
	//
	// This parameter is required.
	Simple []*UpdateLogicalModelRequestSlotsSimple `json:"simple,omitempty" xml:"simple,omitempty" type:"Repeated"`
	// The standard slot. You can specify 1 to 3 source cards. The three slots are globally deduplicated by modelCardId.
	//
	// This parameter is required.
	Standard []*UpdateLogicalModelRequestSlotsStandard `json:"standard,omitempty" xml:"standard,omitempty" type:"Repeated"`
}

func (s UpdateLogicalModelRequestSlots) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestSlots) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestSlots) GetComplex() []*UpdateLogicalModelRequestSlotsComplex {
	return s.Complex
}

func (s *UpdateLogicalModelRequestSlots) GetSimple() []*UpdateLogicalModelRequestSlotsSimple {
	return s.Simple
}

func (s *UpdateLogicalModelRequestSlots) GetStandard() []*UpdateLogicalModelRequestSlotsStandard {
	return s.Standard
}

func (s *UpdateLogicalModelRequestSlots) SetComplex(v []*UpdateLogicalModelRequestSlotsComplex) *UpdateLogicalModelRequestSlots {
	s.Complex = v
	return s
}

func (s *UpdateLogicalModelRequestSlots) SetSimple(v []*UpdateLogicalModelRequestSlotsSimple) *UpdateLogicalModelRequestSlots {
	s.Simple = v
	return s
}

func (s *UpdateLogicalModelRequestSlots) SetStandard(v []*UpdateLogicalModelRequestSlotsStandard) *UpdateLogicalModelRequestSlots {
	s.Standard = v
	return s
}

func (s *UpdateLogicalModelRequestSlots) Validate() error {
	if s.Complex != nil {
		for _, item := range s.Complex {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Simple != nil {
		for _, item := range s.Simple {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Standard != nil {
		for _, item := range s.Standard {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdateLogicalModelRequestSlotsComplex struct {
	// The ID of the actual source card in the same instance. The ID starts with msc-. VM or service overrides are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
}

func (s UpdateLogicalModelRequestSlotsComplex) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestSlotsComplex) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestSlotsComplex) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *UpdateLogicalModelRequestSlotsComplex) SetModelCardId(v string) *UpdateLogicalModelRequestSlotsComplex {
	s.ModelCardId = &v
	return s
}

func (s *UpdateLogicalModelRequestSlotsComplex) Validate() error {
	return dara.Validate(s)
}

type UpdateLogicalModelRequestSlotsSimple struct {
	// The ID of the actual source card in the same instance. The ID starts with msc-. VM or service overrides are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
}

func (s UpdateLogicalModelRequestSlotsSimple) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestSlotsSimple) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestSlotsSimple) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *UpdateLogicalModelRequestSlotsSimple) SetModelCardId(v string) *UpdateLogicalModelRequestSlotsSimple {
	s.ModelCardId = &v
	return s
}

func (s *UpdateLogicalModelRequestSlotsSimple) Validate() error {
	return dara.Validate(s)
}

type UpdateLogicalModelRequestSlotsStandard struct {
	// The ID of the actual source card in the same instance. The ID starts with msc-. VM or service overrides are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
}

func (s UpdateLogicalModelRequestSlotsStandard) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestSlotsStandard) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestSlotsStandard) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *UpdateLogicalModelRequestSlotsStandard) SetModelCardId(v string) *UpdateLogicalModelRequestSlotsStandard {
	s.ModelCardId = &v
	return s
}

func (s *UpdateLogicalModelRequestSlotsStandard) Validate() error {
	return dara.Validate(s)
}

type UpdateLogicalModelRequestTargets struct {
	// The ID of the actual source model card in the same instance. The ID starts with msc-. VM or service overrides are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// msc-d00000000000000000000
	ModelCardId *string `json:"modelCardId,omitempty" xml:"modelCardId,omitempty"`
	// The weight. Valid values: integers from 0 to 10000. The original value is saved. For Mapping, 0 is allowed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Weight *int32 `json:"weight,omitempty" xml:"weight,omitempty"`
}

func (s UpdateLogicalModelRequestTargets) String() string {
	return dara.Prettify(s)
}

func (s UpdateLogicalModelRequestTargets) GoString() string {
	return s.String()
}

func (s *UpdateLogicalModelRequestTargets) GetModelCardId() *string {
	return s.ModelCardId
}

func (s *UpdateLogicalModelRequestTargets) GetWeight() *int32 {
	return s.Weight
}

func (s *UpdateLogicalModelRequestTargets) SetModelCardId(v string) *UpdateLogicalModelRequestTargets {
	s.ModelCardId = &v
	return s
}

func (s *UpdateLogicalModelRequestTargets) SetWeight(v int32) *UpdateLogicalModelRequestTargets {
	s.Weight = &v
	return s
}

func (s *UpdateLogicalModelRequestTargets) Validate() error {
	return dara.Validate(s)
}
