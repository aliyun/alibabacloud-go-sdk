// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMaliciousFileWhitelistConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventName(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetEventName() *string
	SetField(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetField() *string
	SetFieldValue(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetFieldValue() *string
	SetOperator(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetOperator() *string
	SetRemark(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *CreateMaliciousFileWhitelistConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetSource() *string
	SetTargetType(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetTargetType() *string
	SetTargetValue(v string) *CreateMaliciousFileWhitelistConfigRequest
	GetTargetValue() *string
}

type CreateMaliciousFileWhitelistConfigRequest struct {
	// The alert name. Valid values:
	//
	// - ALL: All alerts.
	//
	// example:
	//
	// ALL
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// The field used to determine the whitelist for sensitive file alerts.
	//
	// example:
	//
	// fileMd5
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The expected field value to be whitelisted.
	//
	// example:
	//
	// b2cf9747ee49d8d9b105cf16e078cc16
	FieldValue *string `json:"FieldValue,omitempty" xml:"FieldValue,omitempty"`
	// The operator used for rule evaluation. Valid values:
	//
	// - strEqual: String equality.
	//
	// example:
	//
	// strEqual
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The remark.
	//
	// example:
	//
	// whitelist
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The business source. Valid values:
	//
	// - agentless: Agentless detection.
	//
	// example:
	//
	// agentless
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The target type to which the rule applies. Valid values:
	//
	// - ALL: All assets.
	//
	// - SELECTION_KEY: Assets selected by using the asset selection component.
	//
	// example:
	//
	// ALL
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The target scope. Valid values:
	//
	// - ALL: All assets.
	//
	// - Other values: The key of the asset scope selected by using the asset selection component.
	//
	// example:
	//
	// ALL
	TargetValue *string `json:"TargetValue,omitempty" xml:"TargetValue,omitempty"`
}

func (s CreateMaliciousFileWhitelistConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMaliciousFileWhitelistConfigRequest) GoString() string {
	return s.String()
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetEventName() *string {
	return s.EventName
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetField() *string {
	return s.Field
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetFieldValue() *string {
	return s.FieldValue
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetOperator() *string {
	return s.Operator
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetRemark() *string {
	return s.Remark
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetSource() *string {
	return s.Source
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *CreateMaliciousFileWhitelistConfigRequest) GetTargetValue() *string {
	return s.TargetValue
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetEventName(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.EventName = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetField(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.Field = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetFieldValue(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.FieldValue = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetOperator(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.Operator = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetRemark(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.Remark = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetResourceDirectoryAccountId(v int64) *CreateMaliciousFileWhitelistConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetSource(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.Source = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetTargetType(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.TargetType = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) SetTargetValue(v string) *CreateMaliciousFileWhitelistConfigRequest {
	s.TargetValue = &v
	return s
}

func (s *CreateMaliciousFileWhitelistConfigRequest) Validate() error {
	return dara.Validate(s)
}
