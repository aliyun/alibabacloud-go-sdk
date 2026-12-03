// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCardSmsTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFactorys(v string) *CreateCardSmsTemplateRequest
	GetFactorys() *string
	SetMemo(v string) *CreateCardSmsTemplateRequest
	GetMemo() *string
	SetTemplate(v map[string]interface{}) *CreateCardSmsTemplateRequest
	GetTemplate() map[string]interface{}
	SetTemplateName(v string) *CreateCardSmsTemplateRequest
	GetTemplateName() *string
}

type CreateCardSmsTemplateRequest struct {
	// The manufacturers to which the template is submitted. Valid values:
	//
	// - **HuaWei**: Huawei.
	//
	// - **XiaoMi**: Xiaomi.
	//
	// - **OPPO**: OPPO.
	//
	// - **VIVO**: VIVO.
	//
	// - **MEIZU**: Meizu.
	//
	// - **HONOR**: Honor.
	//
	// > If this parameter is not specified, the system automatically matches the mobile phone manufacturers that support the template.
	//
	// example:
	//
	// ["HuaWei","XiaoMi"]
	Factorys *string `json:"Factorys,omitempty" xml:"Factorys,omitempty"`
	// The description of the uploaded template.
	//
	// example:
	//
	// Image-text template.
	Memo *string `json:"Memo,omitempty" xml:"Memo,omitempty"`
	// The content of the card SMS template.
	//
	// > - For descriptions of fields such as Template, ExtendInfo, TemplateContent, TmpCard, and Action, see [Card SMS template parameter field descriptions](https://help.aliyun.com/document_detail/434929.html).
	//
	// > - The content structure varies depending on the type of card SMS template. For more information, see [Card SMS template examples](https://help.aliyun.com/document_detail/435361.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//        "extendInfo":{
	//
	//               "scene":"HMOVM image-text",
	//
	//               "purpose":"2",
	//
	//               "userExt":{
	//
	//                      "outId":"1234554321"
	//
	//               }
	//
	//        },
	//
	//        "templateContent":{
	//
	//               "pages":[
	//
	//                      {
	//
	// "tmpCards":[
	//
	//                                    {
	//
	//                                           "type":"IMAGE",
	//
	//                                           "srcType":1,
	//
	//                                           "src":"28755",
	//
	//                                           "actionType":"OPEN_APP",
	//
	//                                           "action":{
	//
	//                                                  "target":"https://s.tb.cn/c.KxzZ",
	//
	//                                                  "merchantName":"Test-Image-text template",
	//
	//                                                  "packageName":[
	//
	//                                                         "com.taobao.taobao"],
	//
	//                                                  "floorUrl":"https://s.tb.cn/c.KxzZ"
	//
	//                                           },
	//
	//                                           "positionNumber":1
	//
	//                                    },
	//
	//                                    {
	//
	//                                           "type":"TEXT",
	//
	//                                           "content":"Test- BENZ AMG 2020 Test Drive Invitation",
	//
	//                                           "isTextTitle":true,
	//
	//                                           "positionNumber":2
	//
	//                                    },
	//
	//                                    {
	//
	//                                           "type":"TEXT",
	//
	//                                           "content":"Test-Mercedes-Benz, innovation and passion never die. As an automobile XXXX",
	//
	//                                           "isTextTitle":false,
	//
	//                                           "positionNumber":3
	//
	//                                    },
	//
	//                                    {
	//
	//                                           "type":"BUTTON",
	//
	//                                           "content":"Book a test drive",
	//
	//                                           "actionType":"OPEN_BROWSER",
	//
	//                                           "action":{
	//
	//                                                  "target":"https://www.mercedes-benz.com.cn",
	//
	//                                                  "merchantName":"Test-Redirecting to Mercedes-Benz"
	//
	// },
	//
	//                                           "positionNumber":4
	//
	//                                    }]
	//
	//                      }]
	//
	//        },
	//
	//        "cardSignName":"Alibaba Cloud",
	//
	//        "cardType":5,
	//
	//        "companyName": "Company name"
	//
	// }
	Template map[string]interface{} `json:"Template,omitempty" xml:"Template,omitempty"`
	// The name of the card SMS template.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud image-text template.
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s CreateCardSmsTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCardSmsTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateCardSmsTemplateRequest) GetFactorys() *string {
	return s.Factorys
}

func (s *CreateCardSmsTemplateRequest) GetMemo() *string {
	return s.Memo
}

func (s *CreateCardSmsTemplateRequest) GetTemplate() map[string]interface{} {
	return s.Template
}

func (s *CreateCardSmsTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateCardSmsTemplateRequest) SetFactorys(v string) *CreateCardSmsTemplateRequest {
	s.Factorys = &v
	return s
}

func (s *CreateCardSmsTemplateRequest) SetMemo(v string) *CreateCardSmsTemplateRequest {
	s.Memo = &v
	return s
}

func (s *CreateCardSmsTemplateRequest) SetTemplate(v map[string]interface{}) *CreateCardSmsTemplateRequest {
	s.Template = v
	return s
}

func (s *CreateCardSmsTemplateRequest) SetTemplateName(v string) *CreateCardSmsTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateCardSmsTemplateRequest) Validate() error {
	return dara.Validate(s)
}
