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
	// - **region**: Region.
	//
	// - **assetType**: Asset type.
	//
	// - **tag**: Asset tag.
	//
	// - **clientStatus**: Agent status.
	//
	// - **os**: Operating system.
	//
	// - **safeStatus**: Security risk status (baseline check, vulnerability, and security alert).
	//
	// - **groupId**: Asset group.
	//
	// - **status**: ECS instance running status.
	//
	// This parameter is required.
	//
	// example:
	//
	// region
	ConditionType *string `json:"ConditionType,omitempty" xml:"ConditionType,omitempty"`
	// The additional filter conditions. The value is a JSON-formatted string. Supported keys:
	//
	// - **assetType**: The asset type code.
	//
	// - **tag**: The asset tag ID.
	//
	// - **safeStatus**: The security risk type. Valid values: healthCheck (baseline check), vul (vulnerability), and suspicious (security alert).
	//
	// - **region**: The region ID.
	//
	// - **clientStatus**: The agent status.
	//
	// - **groupId**: The asset group ID.
	//
	// - **os**: The operating system.
	//
	// - **remark**: The asset remark.
	//
	// - **status**: The ECS instance status.
	//
	// - **importentAssetName**: The asset importance.
	//
	// The assetType, tag, region, clientStatus, groupId, and os parameters support multiple values, which are separated by commas (,).
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
	FilterConditions *string `json:"FilterConditions,omitempty" xml:"FilterConditions,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The source IP address of the request. You do not need to specify this parameter. The system automatically obtains the value.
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
