// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasLeftConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConditionType(v string) *DescribeSasLeftConditionRequest
	GetConditionType() *string
	SetFilterConditions(v string) *DescribeSasLeftConditionRequest
	GetFilterConditions() *string
	SetLang(v string) *DescribeSasLeftConditionRequest
	GetLang() *string
	SetSourceIp(v string) *DescribeSasLeftConditionRequest
	GetSourceIp() *string
}

type DescribeSasLeftConditionRequest struct {
	// This parameter is required.
	ConditionType    *string `json:"ConditionType,omitempty" xml:"ConditionType,omitempty"`
	FilterConditions *string `json:"FilterConditions,omitempty" xml:"FilterConditions,omitempty"`
	Lang             *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	SourceIp         *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeSasLeftConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasLeftConditionRequest) GoString() string {
	return s.String()
}

func (s *DescribeSasLeftConditionRequest) GetConditionType() *string {
	return s.ConditionType
}

func (s *DescribeSasLeftConditionRequest) GetFilterConditions() *string {
	return s.FilterConditions
}

func (s *DescribeSasLeftConditionRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSasLeftConditionRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeSasLeftConditionRequest) SetConditionType(v string) *DescribeSasLeftConditionRequest {
	s.ConditionType = &v
	return s
}

func (s *DescribeSasLeftConditionRequest) SetFilterConditions(v string) *DescribeSasLeftConditionRequest {
	s.FilterConditions = &v
	return s
}

func (s *DescribeSasLeftConditionRequest) SetLang(v string) *DescribeSasLeftConditionRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSasLeftConditionRequest) SetSourceIp(v string) *DescribeSasLeftConditionRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeSasLeftConditionRequest) Validate() error {
	return dara.Validate(s)
}
