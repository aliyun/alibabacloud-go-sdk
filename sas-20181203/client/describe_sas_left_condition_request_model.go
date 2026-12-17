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
	// The filter condition type. Valid values:
	//
	// - **region**: region
	//
	// - **assetType**: asset type
	//
	// - **tag**: asset tag
	//
	// - **clientStatus**: client status
	//
	// - **os**: operating system
	//
	// - **safeStatus**: security risk status (baseline check, vulnerability, and security alert)
	//
	// - **groupId**: asset group
	//
	// - **status**: ECS instance running status
	//
	// This parameter is required.
	//
	// example:
	//
	// region
	ConditionType *string `json:"ConditionType,omitempty" xml:"ConditionType,omitempty"`
	// The additional filter conditions. The value is a JSON string. Supported keys:
	//
	// - **assetType**: the asset type code.
	//
	// - **tag**: the asset tag ID.
	//
	// - **safeStatus**: the security risk type. Valid values: healthCheck (baseline check), vul (vulnerability), and suspicious (security alert).
	//
	// - **region**: the region ID.
	//
	// - **clientStatus**: the client status.
	//
	// - **groupId**: the asset group ID.
	//
	// - **os**: the operating system.
	//
	// - **remark**: the asset remark.
	//
	// - **status**: the ECS instance status.
	//
	// - **importentAssetName**: the asset importance.
	//
	// The assetType, tag, region, clientStatus, groupId, and os keys support multiple values separated by commas (,).
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
	FilterConditions *string `json:"FilterConditions,omitempty" xml:"FilterConditions,omitempty"`
	// The language type of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter because the system automatically obtains it.
	//
	// example:
	//
	// 1.2.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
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
