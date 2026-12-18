// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGatewayNetworkAccessOperation interface {
	dara.Model
	String() string
	GoString() string
	SetEffectiveNetworkAccessType(v string) *GatewayNetworkAccessOperation
	GetEffectiveNetworkAccessType() *string
	SetEndpointSecurityGroupId(v string) *GatewayNetworkAccessOperation
	GetEndpointSecurityGroupId() *string
	SetLastErrorCode(v string) *GatewayNetworkAccessOperation
	GetLastErrorCode() *string
	SetLastErrorMessage(v string) *GatewayNetworkAccessOperation
	GetLastErrorMessage() *string
	SetObservedAt(v string) *GatewayNetworkAccessOperation
	GetObservedAt() *string
	SetOperationId(v string) *GatewayNetworkAccessOperation
	GetOperationId() *string
	SetResourceMayBeCharged(v bool) *GatewayNetworkAccessOperation
	GetResourceMayBeCharged() *bool
	SetRetryable(v bool) *GatewayNetworkAccessOperation
	GetRetryable() *bool
	SetSourceNetworkAccessType(v string) *GatewayNetworkAccessOperation
	GetSourceNetworkAccessType() *string
	SetStage(v string) *GatewayNetworkAccessOperation
	GetStage() *string
	SetStatus(v string) *GatewayNetworkAccessOperation
	GetStatus() *string
	SetTargetNetworkAccessType(v string) *GatewayNetworkAccessOperation
	GetTargetNetworkAccessType() *string
}

type GatewayNetworkAccessOperation struct {
	// The currently effective mode, distinguished from the target mode being implemented.
	//
	// example:
	//
	// Internet
	EffectiveNetworkAccessType *string `json:"effectiveNetworkAccessType,omitempty" xml:"effectiveNetworkAccessType,omitempty"`
	// The private network security group ID fixed for this operation. The original value must be used for recovery operations.
	//
	// example:
	//
	// sg-bp1abc1234567890****
	EndpointSecurityGroupId *string `json:"endpointSecurityGroupId,omitempty" xml:"endpointSecurityGroupId,omitempty"`
	// The error code of the most recent operation.
	//
	// example:
	//
	// NetworkAccessNotConverged
	LastErrorCode *string `json:"lastErrorCode,omitempty" xml:"lastErrorCode,omitempty"`
	// The error details of the most recent operation.
	//
	// example:
	//
	// The network endpoint switchover is not complete. Check the dependencies and retry the original operation
	LastErrorMessage *string `json:"lastErrorMessage,omitempty" xml:"lastErrorMessage,omitempty"`
	// The most recent observation time in RFC3339 format.
	//
	// example:
	//
	// 2026-12-17T07:15:30.123Z
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// The ID of the network change operation. Explicit retries must include the original ID.
	//
	// example:
	//
	// b6324124-9abd-4166-845a-332e7730a141
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// Indicates whether uncleared endpoint resources remain, which may continue to incur charges.
	ResourceMayBeCharged *bool `json:"resourceMayBeCharged,omitempty" xml:"resourceMayBeCharged,omitempty"`
	// Specifies whether a retry with the original operation ID and parameters is allowed after a failure.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// The effective mode at the start of the operation: Internet, Intranet, or InternetAndIntranet.
	//
	// example:
	//
	// Internet
	SourceNetworkAccessType *string `json:"sourceNetworkAccessType,omitempty" xml:"sourceNetworkAccessType,omitempty"`
	// The most recently persisted execution stage.
	//
	// example:
	//
	// Pending
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// The operation status: Processing, Failed, or Succeeded. Only Succeeded indicates that the change is complete.
	//
	// example:
	//
	// Failed
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The target mode for this operation: Internet, Intranet, or InternetAndIntranet.
	//
	// example:
	//
	// InternetAndIntranet
	TargetNetworkAccessType *string `json:"targetNetworkAccessType,omitempty" xml:"targetNetworkAccessType,omitempty"`
}

func (s GatewayNetworkAccessOperation) String() string {
	return dara.Prettify(s)
}

func (s GatewayNetworkAccessOperation) GoString() string {
	return s.String()
}

func (s *GatewayNetworkAccessOperation) GetEffectiveNetworkAccessType() *string {
	return s.EffectiveNetworkAccessType
}

func (s *GatewayNetworkAccessOperation) GetEndpointSecurityGroupId() *string {
	return s.EndpointSecurityGroupId
}

func (s *GatewayNetworkAccessOperation) GetLastErrorCode() *string {
	return s.LastErrorCode
}

func (s *GatewayNetworkAccessOperation) GetLastErrorMessage() *string {
	return s.LastErrorMessage
}

func (s *GatewayNetworkAccessOperation) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *GatewayNetworkAccessOperation) GetOperationId() *string {
	return s.OperationId
}

func (s *GatewayNetworkAccessOperation) GetResourceMayBeCharged() *bool {
	return s.ResourceMayBeCharged
}

func (s *GatewayNetworkAccessOperation) GetRetryable() *bool {
	return s.Retryable
}

func (s *GatewayNetworkAccessOperation) GetSourceNetworkAccessType() *string {
	return s.SourceNetworkAccessType
}

func (s *GatewayNetworkAccessOperation) GetStage() *string {
	return s.Stage
}

func (s *GatewayNetworkAccessOperation) GetStatus() *string {
	return s.Status
}

func (s *GatewayNetworkAccessOperation) GetTargetNetworkAccessType() *string {
	return s.TargetNetworkAccessType
}

func (s *GatewayNetworkAccessOperation) SetEffectiveNetworkAccessType(v string) *GatewayNetworkAccessOperation {
	s.EffectiveNetworkAccessType = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetEndpointSecurityGroupId(v string) *GatewayNetworkAccessOperation {
	s.EndpointSecurityGroupId = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetLastErrorCode(v string) *GatewayNetworkAccessOperation {
	s.LastErrorCode = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetLastErrorMessage(v string) *GatewayNetworkAccessOperation {
	s.LastErrorMessage = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetObservedAt(v string) *GatewayNetworkAccessOperation {
	s.ObservedAt = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetOperationId(v string) *GatewayNetworkAccessOperation {
	s.OperationId = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetResourceMayBeCharged(v bool) *GatewayNetworkAccessOperation {
	s.ResourceMayBeCharged = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetRetryable(v bool) *GatewayNetworkAccessOperation {
	s.Retryable = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetSourceNetworkAccessType(v string) *GatewayNetworkAccessOperation {
	s.SourceNetworkAccessType = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetStage(v string) *GatewayNetworkAccessOperation {
	s.Stage = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetStatus(v string) *GatewayNetworkAccessOperation {
	s.Status = &v
	return s
}

func (s *GatewayNetworkAccessOperation) SetTargetNetworkAccessType(v string) *GatewayNetworkAccessOperation {
	s.TargetNetworkAccessType = &v
	return s
}

func (s *GatewayNetworkAccessOperation) Validate() error {
	return dara.Validate(s)
}
