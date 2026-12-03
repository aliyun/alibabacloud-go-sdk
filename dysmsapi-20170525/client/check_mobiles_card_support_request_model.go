// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckMobilesCardSupportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMobiles(v []map[string]interface{}) *CheckMobilesCardSupportRequest
	GetMobiles() []map[string]interface{}
	SetTemplateCode(v string) *CheckMobilesCardSupportRequest
	GetTemplateCode() *string
}

type CheckMobilesCardSupportRequest struct {
	// The list of phone numbers to query.
	//
	// This parameter is required.
	Mobiles []map[string]interface{} `json:"Mobiles,omitempty" xml:"Mobiles,omitempty" type:"Repeated"`
	// The code of the card message template.
	//
	// Log on to the China Short Message Service console and go to the [China Card Messages](https://dysms.console.aliyun.com/domestic/card) page. On the **Template Management*	- tab, view the list of card message templates.
	//
	// >The template must be added and approved.
	//
	// This parameter is required.
	//
	// example:
	//
	// CARD_SMS_****
	TemplateCode *string `json:"TemplateCode,omitempty" xml:"TemplateCode,omitempty"`
}

func (s CheckMobilesCardSupportRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckMobilesCardSupportRequest) GoString() string {
	return s.String()
}

func (s *CheckMobilesCardSupportRequest) GetMobiles() []map[string]interface{} {
	return s.Mobiles
}

func (s *CheckMobilesCardSupportRequest) GetTemplateCode() *string {
	return s.TemplateCode
}

func (s *CheckMobilesCardSupportRequest) SetMobiles(v []map[string]interface{}) *CheckMobilesCardSupportRequest {
	s.Mobiles = v
	return s
}

func (s *CheckMobilesCardSupportRequest) SetTemplateCode(v string) *CheckMobilesCardSupportRequest {
	s.TemplateCode = &v
	return s
}

func (s *CheckMobilesCardSupportRequest) Validate() error {
	return dara.Validate(s)
}
