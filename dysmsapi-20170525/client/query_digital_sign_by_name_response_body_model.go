// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDigitalSignByNameResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *QueryDigitalSignByNameResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *QueryDigitalSignByNameResponseBody
	GetCode() *string
	SetData(v map[string]interface{}) *QueryDigitalSignByNameResponseBody
	GetData() map[string]interface{}
	SetMessage(v string) *QueryDigitalSignByNameResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryDigitalSignByNameResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryDigitalSignByNameResponseBody
	GetSuccess() *bool
}

type QueryDigitalSignByNameResponseBody struct {
	// The details of the access denial. This field is returned only when RAM authentication fails.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code. A value of OK indicates success, and other values indicate error codes.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// - gmtModified: The last modification time.
	//
	// - creator: The ID of the creator.
	//
	// - signName: The name of the SMS signature.
	//
	// - qualificationId: The qualification ID, which is the ID of the qualification created by using the API operation or the console.
	//
	// - signIndustry: The industry type. Valid values: 0: General (GENERAL). 1: E-commerce and retail (ECOMMERCE).
	//
	// - signVersion: The signature version. The number is updated upon version iteration. The current value is 1.
	//
	// - telecomRegisterStatus: The registration status with China Telecom. Valid values: 0: Registration failed. 3: Registration succeeded. -1: Registering. -2: Not registered.
	//
	// - signCode: The code of the SMS signature.
	//
	// - gmtCreate: The creation time.
	//
	// - signId: The signature ID, which is the unique identifier of the signature in the system.
	//
	// - mobileRegisterStatus: The registration status with China Mobile.
	//
	// - SignSource: The source of the signature. Valid values: 0: The full name or abbreviation of an enterprise or institution. 2: The full name or abbreviation of an app. 5: The full name or abbreviation of a trademark. 7: E-commerce or flagship store (this type can only be created by using the API operation).
	//
	// - mobileAvailableStatus: The availability on China Mobile. Valid values: 0: Unavailable. 1: Available. When creating a template or sending a digital SMS message, select an available signature whenever possible.
	//
	// - unicomRegisterStatus: The registration status with China Unicom. Valid values: 0: Registration failed. 3: Registration succeeded. -1: Registering. -2: Not registered.
	//
	// - unicomAvailableStatus: The availability on China Unicom. Valid values: 0: Unavailable. 1: Available. When creating a template or sending a digital SMS message, select an available signature whenever possible.
	//
	// - telecomAvailableStatus: The availability on China Telecom. Valid values: 0: Unavailable. 1: Available. When creating a template or sending a digital SMS message, select an available signature whenever possible.
	//
	// example:
	//
	// {"gmtModified":1770005896000,"creator":"UID:1498275912899720","signName":"Rejection reason","qualificationId":2757722,"qualificationVersion":1768974751432,"signIndustry":0,"registerStatueReason":{},"signVersion":1,"remark":"","telecomRegisterStatus":-1,"signCode":"DIGSIGN_100000168688001_1769050485148_pYZu1","gmtCreate":1769050485000,"signId":22784769,"mobileRegisterStatus":-1,"signSource":0,"mobileAvailableStatus":0,"attachmentList":[],"unicomRegisterStatus":3,"unicomAvailableStatus":1,"signType":1,"telecomAvailableStatus":0,"extendMessage":"{}"}
	Data map[string]interface{} `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F655A8D5-B967-440B-8683-DAD6FF8DE990
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values: true: Successful. false: Failed.
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryDigitalSignByNameResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryDigitalSignByNameResponseBody) GoString() string {
	return s.String()
}

func (s *QueryDigitalSignByNameResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *QueryDigitalSignByNameResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryDigitalSignByNameResponseBody) GetData() map[string]interface{} {
	return s.Data
}

func (s *QueryDigitalSignByNameResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryDigitalSignByNameResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryDigitalSignByNameResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryDigitalSignByNameResponseBody) SetAccessDeniedDetail(v string) *QueryDigitalSignByNameResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *QueryDigitalSignByNameResponseBody) SetCode(v string) *QueryDigitalSignByNameResponseBody {
	s.Code = &v
	return s
}

func (s *QueryDigitalSignByNameResponseBody) SetData(v map[string]interface{}) *QueryDigitalSignByNameResponseBody {
	s.Data = v
	return s
}

func (s *QueryDigitalSignByNameResponseBody) SetMessage(v string) *QueryDigitalSignByNameResponseBody {
	s.Message = &v
	return s
}

func (s *QueryDigitalSignByNameResponseBody) SetRequestId(v string) *QueryDigitalSignByNameResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryDigitalSignByNameResponseBody) SetSuccess(v bool) *QueryDigitalSignByNameResponseBody {
	s.Success = &v
	return s
}

func (s *QueryDigitalSignByNameResponseBody) Validate() error {
	return dara.Validate(s)
}
