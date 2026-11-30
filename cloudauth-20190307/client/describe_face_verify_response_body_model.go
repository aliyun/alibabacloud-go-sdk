// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFaceVerifyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeFaceVerifyResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeFaceVerifyResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeFaceVerifyResponseBody
	GetRequestId() *string
	SetResultObject(v *DescribeFaceVerifyResponseBodyResultObject) *DescribeFaceVerifyResponseBody
	GetResultObject() *DescribeFaceVerifyResponseBodyResultObject
}

type DescribeFaceVerifyResponseBody struct {
	// The return code. A value of 200 indicates success, and other values indicate failure.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 130A2C10-B9EE-4D84-88E3-5384FF039795
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned result information.
	ResultObject *DescribeFaceVerifyResponseBodyResultObject `json:"ResultObject,omitempty" xml:"ResultObject,omitempty" type:"Struct"`
}

func (s DescribeFaceVerifyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeFaceVerifyResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeFaceVerifyResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeFaceVerifyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeFaceVerifyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeFaceVerifyResponseBody) GetResultObject() *DescribeFaceVerifyResponseBodyResultObject {
	return s.ResultObject
}

func (s *DescribeFaceVerifyResponseBody) SetCode(v string) *DescribeFaceVerifyResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeFaceVerifyResponseBody) SetMessage(v string) *DescribeFaceVerifyResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeFaceVerifyResponseBody) SetRequestId(v string) *DescribeFaceVerifyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeFaceVerifyResponseBody) SetResultObject(v *DescribeFaceVerifyResponseBodyResultObject) *DescribeFaceVerifyResponseBody {
	s.ResultObject = v
	return s
}

func (s *DescribeFaceVerifyResponseBody) Validate() error {
	if s.ResultObject != nil {
		if err := s.ResultObject.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeFaceVerifyResponseBodyResultObject struct {
	// The result of degraded authentication.
	//
	// example:
	//
	// {\"certifyId\":\"ab110b7bbfea6631b37bc472797ac923\",\"degradeType\":\"ALIPAY\",\"passed\":\"T\"}
	DegradeInfo *string `json:"DegradeInfo,omitempty" xml:"DegradeInfo,omitempty"`
	// The device risk tag.
	//
	// example:
	//
	// ROOT,VPN,HOOK
	DeviceRisk *string `json:"DeviceRisk,omitempty" xml:"DeviceRisk,omitempty"`
	// The device token.
	//
	// example:
	//
	// McozS1ZWRcRZStlERcZZo_QOytx5jcgZoZJEoRLOxxxxxxx
	DeviceToken *string `json:"DeviceToken,omitempty" xml:"DeviceToken,omitempty"`
	// The subject information of the authentication. This parameter is empty in common authentication scenarios.
	//
	// example:
	//
	// null
	IdentityInfo *string `json:"IdentityInfo,omitempty" xml:"IdentityInfo,omitempty"`
	// The attachment information of the authenticated subject, which mainly includes image materials. The value is in JSON format. For more information, see the following example.
	//
	// example:
	//
	// {"faceAttack": "F","facialPictureFront": {"qualityScore": 88.3615493774414,"pictureUrl": "https://cn-shanghai-aliyun-cloudauth-xxxxxx.oss-cn-shanghai.aliyuncs.com/verify/xxxxx/xxxxx.jpeg","ossBucketName": "cn-shanghai-aliyun-cloudauth-1260051251634779","ossObjectName": "verify/1260051251634779/6ba7bcfccf33f56cdb44ed086f36ce3e0.jpeg"}}
	MaterialInfo *string `json:"MaterialInfo,omitempty" xml:"MaterialInfo,omitempty"`
	// Specifies whether the authentication is passed. Valid values:
	//
	// - T: Passed.
	//
	// - F: Not passed.
	//
	// example:
	//
	// T
	Passed *string `json:"Passed,omitempty" xml:"Passed,omitempty"`
	// The description of the authentication result. For more information, see the SubCode description below.
	//
	// example:
	//
	// 200
	SubCode *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
	// Indicates whether the response is successful.
	//
	// example:
	//
	// True
	Success *string `json:"Success,omitempty" xml:"Success,omitempty"`
	// The identity information entered by the user and the corresponding encoding recorded in the rare character mode. The returned data is a JSON-formatted string. If the name does not contain rare characters, an empty string is returned.
	//
	// - name: The name entered by the user.
	//
	// - verifyName: The final name encoding that passes the verification. For example, if a rare character is verified through transcoding, the user enters "Wang Xiansheng" but the actual verified name is "Wang Xiansheng".
	//
	// - number: The ID card number entered by the user.
	//
	// example:
	//
	// {
	//
	//   "number": "610***********1110",
	//
	//   "name": "Mr. Wang",
	//
	//   "verifyName": "Mr. W"
	//
	// }
	UserInfo *string `json:"UserInfo,omitempty" xml:"UserInfo,omitempty"`
}

func (s DescribeFaceVerifyResponseBodyResultObject) String() string {
	return dara.Prettify(s)
}

func (s DescribeFaceVerifyResponseBodyResultObject) GoString() string {
	return s.String()
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetDegradeInfo() *string {
	return s.DegradeInfo
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetDeviceRisk() *string {
	return s.DeviceRisk
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetDeviceToken() *string {
	return s.DeviceToken
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetIdentityInfo() *string {
	return s.IdentityInfo
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetMaterialInfo() *string {
	return s.MaterialInfo
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetPassed() *string {
	return s.Passed
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetSubCode() *string {
	return s.SubCode
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetSuccess() *string {
	return s.Success
}

func (s *DescribeFaceVerifyResponseBodyResultObject) GetUserInfo() *string {
	return s.UserInfo
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetDegradeInfo(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.DegradeInfo = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetDeviceRisk(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.DeviceRisk = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetDeviceToken(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.DeviceToken = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetIdentityInfo(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.IdentityInfo = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetMaterialInfo(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.MaterialInfo = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetPassed(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.Passed = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetSubCode(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.SubCode = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetSuccess(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.Success = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) SetUserInfo(v string) *DescribeFaceVerifyResponseBodyResultObject {
	s.UserInfo = &v
	return s
}

func (s *DescribeFaceVerifyResponseBodyResultObject) Validate() error {
	return dara.Validate(s)
}
