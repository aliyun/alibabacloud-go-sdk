// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCardSmsTemplateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFactorys(v string) *CreateCardSmsTemplateShrinkRequest
	GetFactorys() *string
	SetMemo(v string) *CreateCardSmsTemplateShrinkRequest
	GetMemo() *string
	SetTemplateShrink(v string) *CreateCardSmsTemplateShrinkRequest
	GetTemplateShrink() *string
	SetTemplateName(v string) *CreateCardSmsTemplateShrinkRequest
	GetTemplateName() *string
}

type CreateCardSmsTemplateShrinkRequest struct {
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
	TemplateShrink *string `json:"Template,omitempty" xml:"Template,omitempty"`
	// The name of the card SMS template.
	//
	// This parameter is required.
	//
	// example:
	//
	// Alibaba Cloud image-text template.
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
}

func (s CreateCardSmsTemplateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCardSmsTemplateShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateCardSmsTemplateShrinkRequest) GetFactorys() *string {
	return s.Factorys
}

func (s *CreateCardSmsTemplateShrinkRequest) GetMemo() *string {
	return s.Memo
}

func (s *CreateCardSmsTemplateShrinkRequest) GetTemplateShrink() *string {
	return s.TemplateShrink
}

func (s *CreateCardSmsTemplateShrinkRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *CreateCardSmsTemplateShrinkRequest) SetFactorys(v string) *CreateCardSmsTemplateShrinkRequest {
	s.Factorys = &v
	return s
}

func (s *CreateCardSmsTemplateShrinkRequest) SetMemo(v string) *CreateCardSmsTemplateShrinkRequest {
	s.Memo = &v
	return s
}

func (s *CreateCardSmsTemplateShrinkRequest) SetTemplateShrink(v string) *CreateCardSmsTemplateShrinkRequest {
	s.TemplateShrink = &v
	return s
}

func (s *CreateCardSmsTemplateShrinkRequest) SetTemplateName(v string) *CreateCardSmsTemplateShrinkRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateCardSmsTemplateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
