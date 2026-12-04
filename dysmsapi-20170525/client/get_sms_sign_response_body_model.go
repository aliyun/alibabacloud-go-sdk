// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSmsSignResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppIcpRecordId(v int64) *GetSmsSignResponseBody
	GetAppIcpRecordId() *int64
	SetApplyScene(v string) *GetSmsSignResponseBody
	GetApplyScene() *string
	SetAuditInfo(v *GetSmsSignResponseBodyAuditInfo) *GetSmsSignResponseBody
	GetAuditInfo() *GetSmsSignResponseBodyAuditInfo
	SetAuthorizationLetterAuditPass(v bool) *GetSmsSignResponseBody
	GetAuthorizationLetterAuditPass() *bool
	SetAuthorizationLetterId(v int64) *GetSmsSignResponseBody
	GetAuthorizationLetterId() *int64
	SetCode(v string) *GetSmsSignResponseBody
	GetCode() *string
	SetCreateDate(v string) *GetSmsSignResponseBody
	GetCreateDate() *string
	SetFileUrlList(v []*string) *GetSmsSignResponseBody
	GetFileUrlList() []*string
	SetMessage(v string) *GetSmsSignResponseBody
	GetMessage() *string
	SetOrderId(v string) *GetSmsSignResponseBody
	GetOrderId() *string
	SetQualificationId(v int64) *GetSmsSignResponseBody
	GetQualificationId() *int64
	SetRegisterResult(v int32) *GetSmsSignResponseBody
	GetRegisterResult() *int32
	SetRemark(v string) *GetSmsSignResponseBody
	GetRemark() *string
	SetRequestId(v string) *GetSmsSignResponseBody
	GetRequestId() *string
	SetSignCode(v string) *GetSmsSignResponseBody
	GetSignCode() *string
	SetSignIspRegisterDetailList(v []*GetSmsSignResponseBodySignIspRegisterDetailList) *GetSmsSignResponseBody
	GetSignIspRegisterDetailList() []*GetSmsSignResponseBodySignIspRegisterDetailList
	SetSignName(v string) *GetSmsSignResponseBody
	GetSignName() *string
	SetSignStatus(v int64) *GetSmsSignResponseBody
	GetSignStatus() *int64
	SetSignTag(v string) *GetSmsSignResponseBody
	GetSignTag() *string
	SetSignUsage(v string) *GetSmsSignResponseBody
	GetSignUsage() *string
	SetThirdParty(v bool) *GetSmsSignResponseBody
	GetThirdParty() *bool
	SetTrademarkId(v int64) *GetSmsSignResponseBody
	GetTrademarkId() *int64
}

type GetSmsSignResponseBody struct {
	// The ID of the app ICP filing entity.
	//
	// example:
	//
	// 1000009***123
	AppIcpRecordId *int64 `json:"AppIcpRecordId,omitempty" xml:"AppIcpRecordId,omitempty"`
	// The content of common scenarios.
	//
	// example:
	//
	// http://www.aliyun.com/
	ApplyScene *string `json:"ApplyScene,omitempty" xml:"ApplyScene,omitempty"`
	// The review information.
	AuditInfo *GetSmsSignResponseBodyAuditInfo `json:"AuditInfo,omitempty" xml:"AuditInfo,omitempty" type:"Struct"`
	// The review status of the letter of authorization. Valid values:
	//
	// - true: Approved.
	//
	// - false: Not approved (includes all statuses other than approved).
	//
	// example:
	//
	// true
	AuthorizationLetterAuditPass *bool `json:"AuthorizationLetterAuditPass,omitempty" xml:"AuthorizationLetterAuditPass,omitempty"`
	// The ID of the letter of authorization.
	//
	// example:
	//
	// 1000********1234
	AuthorizationLetterId *int64 `json:"AuthorizationLetterId,omitempty" xml:"AuthorizationLetterId,omitempty"`
	// The status code of the request. Valid values:
	//
	// - OK: The request is successful.
	//
	// - For other error codes, see [API error codes](https://help.aliyun.com/document_detail/101346.html).
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The date and time when the text message signature was created. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2024-06-03 10:02:34
	CreateDate *string `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	// The list of additional materials, which includes supplementary uploaded business proof files or business screenshot files.
	FileUrlList []*string `json:"FileUrlList,omitempty" xml:"FileUrlList,omitempty" type:"Repeated"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ticket ID.
	//
	// Reviewers use this parameter when querying the review. You must provide this ticket ID when you request to expedite the review.
	//
	// example:
	//
	// 20044156924
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The ID of the qualification. This is the ID of the qualification associated with the signature application.
	//
	// example:
	//
	// 2004393****
	QualificationId *int64 `json:"QualificationId,omitempty" xml:"QualificationId,omitempty"`
	// **[Deprecated]*	- Use SignIspRegisterDetailList to view the real-name registration results for each carrier.
	//
	// The real-name registration result of the signature. Valid values:
	//
	// - 0: Registration failed.
	//
	// - 1: Registration successful.
	//
	// - 2: Registration invalid.
	//
	// - -1: No status.
	//
	// For more information about signature real-name registration and recommended operations, see [More content and recommended operations for signature real-name registration](https://help.aliyun.com/document_detail/2873145.html).
	//
	// example:
	//
	// 1
	RegisterResult *int32 `json:"RegisterResult,omitempty" xml:"RegisterResult,omitempty"`
	// The scenario description of the text message signature. The description cannot exceed 200 characters in length.
	//
	// example:
	//
	// Verification code for logon scenarios
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the request. This ID is a unique identifier generated by Alibaba Cloud for the request and can be used to troubleshoot and locate issues.
	//
	// example:
	//
	// F655A8D5-B967-440B-8683-DAD6FF8DE990
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The code of the text message signature.
	//
	// example:
	//
	// SIGN_100000077042023_17174665*****_ZM2kG
	SignCode *string `json:"SignCode,omitempty" xml:"SignCode,omitempty"`
	// The list of carrier registration statuses. To obtain the returned data for this parameter, you must [update the SDK](https://api.aliyun.com/api-tools/sdk/Dysmsapi?version=2017-05-25&language=java-tea&tab=primer-doc) to version 4.1.2 or later.
	SignIspRegisterDetailList []*GetSmsSignResponseBodySignIspRegisterDetailList `json:"SignIspRegisterDetailList,omitempty" xml:"SignIspRegisterDetailList,omitempty" type:"Repeated"`
	// The name of the text message signature.
	//
	// example:
	//
	// Logon verification
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The review status of the signature. Valid values:
	//
	// - **0**: Under review.
	//
	// - **1**: Approved.
	//
	// - **2**: Rejected. Check the AuditInfo.RejectInfo response parameter for the rejection reason.
	//
	// - **10**: Review canceled.
	//
	// example:
	//
	// 2
	SignStatus *int64 `json:"SignStatus,omitempty" xml:"SignStatus,omitempty"`
	// The signature tag. Valid values:
	//
	// - 2: Custom signature created by the user.
	//
	// - 3: Signature provided by the system.
	//
	// - 4: Test signature.
	//
	// - 5: Trial signature.
	//
	// example:
	//
	// 2
	SignTag *string `json:"SignTag,omitempty" xml:"SignTag,omitempty"`
	// The scenarios of the signature.
	//
	// example:
	//
	// Registered trademark name
	SignUsage *string `json:"SignUsage,omitempty" xml:"SignUsage,omitempty"`
	// Specifies whether the signature is for self-use or third-party use.
	//
	// - false: Self-use (default value).
	//
	// - true: Third-party use.
	//
	// example:
	//
	// false
	ThirdParty *bool `json:"ThirdParty,omitempty" xml:"ThirdParty,omitempty"`
	// The ID of the trademark entity.
	//
	// example:
	//
	// 1000009081***
	TrademarkId *int64 `json:"TrademarkId,omitempty" xml:"TrademarkId,omitempty"`
}

func (s GetSmsSignResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSmsSignResponseBody) GoString() string {
	return s.String()
}

func (s *GetSmsSignResponseBody) GetAppIcpRecordId() *int64 {
	return s.AppIcpRecordId
}

func (s *GetSmsSignResponseBody) GetApplyScene() *string {
	return s.ApplyScene
}

func (s *GetSmsSignResponseBody) GetAuditInfo() *GetSmsSignResponseBodyAuditInfo {
	return s.AuditInfo
}

func (s *GetSmsSignResponseBody) GetAuthorizationLetterAuditPass() *bool {
	return s.AuthorizationLetterAuditPass
}

func (s *GetSmsSignResponseBody) GetAuthorizationLetterId() *int64 {
	return s.AuthorizationLetterId
}

func (s *GetSmsSignResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSmsSignResponseBody) GetCreateDate() *string {
	return s.CreateDate
}

func (s *GetSmsSignResponseBody) GetFileUrlList() []*string {
	return s.FileUrlList
}

func (s *GetSmsSignResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSmsSignResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *GetSmsSignResponseBody) GetQualificationId() *int64 {
	return s.QualificationId
}

func (s *GetSmsSignResponseBody) GetRegisterResult() *int32 {
	return s.RegisterResult
}

func (s *GetSmsSignResponseBody) GetRemark() *string {
	return s.Remark
}

func (s *GetSmsSignResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSmsSignResponseBody) GetSignCode() *string {
	return s.SignCode
}

func (s *GetSmsSignResponseBody) GetSignIspRegisterDetailList() []*GetSmsSignResponseBodySignIspRegisterDetailList {
	return s.SignIspRegisterDetailList
}

func (s *GetSmsSignResponseBody) GetSignName() *string {
	return s.SignName
}

func (s *GetSmsSignResponseBody) GetSignStatus() *int64 {
	return s.SignStatus
}

func (s *GetSmsSignResponseBody) GetSignTag() *string {
	return s.SignTag
}

func (s *GetSmsSignResponseBody) GetSignUsage() *string {
	return s.SignUsage
}

func (s *GetSmsSignResponseBody) GetThirdParty() *bool {
	return s.ThirdParty
}

func (s *GetSmsSignResponseBody) GetTrademarkId() *int64 {
	return s.TrademarkId
}

func (s *GetSmsSignResponseBody) SetAppIcpRecordId(v int64) *GetSmsSignResponseBody {
	s.AppIcpRecordId = &v
	return s
}

func (s *GetSmsSignResponseBody) SetApplyScene(v string) *GetSmsSignResponseBody {
	s.ApplyScene = &v
	return s
}

func (s *GetSmsSignResponseBody) SetAuditInfo(v *GetSmsSignResponseBodyAuditInfo) *GetSmsSignResponseBody {
	s.AuditInfo = v
	return s
}

func (s *GetSmsSignResponseBody) SetAuthorizationLetterAuditPass(v bool) *GetSmsSignResponseBody {
	s.AuthorizationLetterAuditPass = &v
	return s
}

func (s *GetSmsSignResponseBody) SetAuthorizationLetterId(v int64) *GetSmsSignResponseBody {
	s.AuthorizationLetterId = &v
	return s
}

func (s *GetSmsSignResponseBody) SetCode(v string) *GetSmsSignResponseBody {
	s.Code = &v
	return s
}

func (s *GetSmsSignResponseBody) SetCreateDate(v string) *GetSmsSignResponseBody {
	s.CreateDate = &v
	return s
}

func (s *GetSmsSignResponseBody) SetFileUrlList(v []*string) *GetSmsSignResponseBody {
	s.FileUrlList = v
	return s
}

func (s *GetSmsSignResponseBody) SetMessage(v string) *GetSmsSignResponseBody {
	s.Message = &v
	return s
}

func (s *GetSmsSignResponseBody) SetOrderId(v string) *GetSmsSignResponseBody {
	s.OrderId = &v
	return s
}

func (s *GetSmsSignResponseBody) SetQualificationId(v int64) *GetSmsSignResponseBody {
	s.QualificationId = &v
	return s
}

func (s *GetSmsSignResponseBody) SetRegisterResult(v int32) *GetSmsSignResponseBody {
	s.RegisterResult = &v
	return s
}

func (s *GetSmsSignResponseBody) SetRemark(v string) *GetSmsSignResponseBody {
	s.Remark = &v
	return s
}

func (s *GetSmsSignResponseBody) SetRequestId(v string) *GetSmsSignResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSmsSignResponseBody) SetSignCode(v string) *GetSmsSignResponseBody {
	s.SignCode = &v
	return s
}

func (s *GetSmsSignResponseBody) SetSignIspRegisterDetailList(v []*GetSmsSignResponseBodySignIspRegisterDetailList) *GetSmsSignResponseBody {
	s.SignIspRegisterDetailList = v
	return s
}

func (s *GetSmsSignResponseBody) SetSignName(v string) *GetSmsSignResponseBody {
	s.SignName = &v
	return s
}

func (s *GetSmsSignResponseBody) SetSignStatus(v int64) *GetSmsSignResponseBody {
	s.SignStatus = &v
	return s
}

func (s *GetSmsSignResponseBody) SetSignTag(v string) *GetSmsSignResponseBody {
	s.SignTag = &v
	return s
}

func (s *GetSmsSignResponseBody) SetSignUsage(v string) *GetSmsSignResponseBody {
	s.SignUsage = &v
	return s
}

func (s *GetSmsSignResponseBody) SetThirdParty(v bool) *GetSmsSignResponseBody {
	s.ThirdParty = &v
	return s
}

func (s *GetSmsSignResponseBody) SetTrademarkId(v int64) *GetSmsSignResponseBody {
	s.TrademarkId = &v
	return s
}

func (s *GetSmsSignResponseBody) Validate() error {
	if s.AuditInfo != nil {
		if err := s.AuditInfo.Validate(); err != nil {
			return err
		}
	}
	if s.SignIspRegisterDetailList != nil {
		for _, item := range s.SignIspRegisterDetailList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSmsSignResponseBodyAuditInfo struct {
	// The review time. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2024-06-03 12:02:34
	AuditDate *string `json:"AuditDate,omitempty" xml:"AuditDate,omitempty"`
	// The reason for the rejection.
	//
	// example:
	//
	// It cannot be determined whether this signature can be applied for based on the qualification information
	RejectInfo *string `json:"RejectInfo,omitempty" xml:"RejectInfo,omitempty"`
}

func (s GetSmsSignResponseBodyAuditInfo) String() string {
	return dara.Prettify(s)
}

func (s GetSmsSignResponseBodyAuditInfo) GoString() string {
	return s.String()
}

func (s *GetSmsSignResponseBodyAuditInfo) GetAuditDate() *string {
	return s.AuditDate
}

func (s *GetSmsSignResponseBodyAuditInfo) GetRejectInfo() *string {
	return s.RejectInfo
}

func (s *GetSmsSignResponseBodyAuditInfo) SetAuditDate(v string) *GetSmsSignResponseBodyAuditInfo {
	s.AuditDate = &v
	return s
}

func (s *GetSmsSignResponseBodyAuditInfo) SetRejectInfo(v string) *GetSmsSignResponseBodyAuditInfo {
	s.RejectInfo = &v
	return s
}

func (s *GetSmsSignResponseBodyAuditInfo) Validate() error {
	return dara.Validate(s)
}

type GetSmsSignResponseBodySignIspRegisterDetailList struct {
	// The carrier type. Valid values:
	//
	// - **mobile**: China Mobile.
	//
	// - **unicom**: China Unicom.
	//
	// - **telecom**: China Telecom.
	//
	// example:
	//
	// telecom
	OperatorCode *string `json:"OperatorCode,omitempty" xml:"OperatorCode,omitempty"`
	// The feedback time from the carrier. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2025-06-13 15:55:26
	OperatorCompleteTime *string `json:"OperatorCompleteTime,omitempty" xml:"OperatorCompleteTime,omitempty"`
	// The product type. Valid values:
	//
	// - **verify**: Verification code.
	//
	// - **notify**: Notification.
	//
	// - **market**: Promotion.
	//
	// example:
	//
	// verify
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The registration status. Valid values:
	//
	// - **0**: Registration failed. The reason may be that the qualification information is inconsistent with the Ministry of Industry and Information Technology (MIIT) registration information or the carrier does not support it. Log on to the [Short Message Service console](https://dysms.console.aliyun.com/domestic/text/sign) to view the specific failure reason and follow the prompts.
	//
	// - **1**: Registered and pending verification. At least one sub-port carrier has returned a successful registration result. Send verification codes and notification messages to mobile phone numbers of different carriers in small batches and multiple times for verification.
	//
	// - **2**: Registration invalid. The registration result becomes invalid when the signature has no sending records for more than 6 months. To reuse the signature, initiate the registration again in the [Short Message Service console](https://dysms.console.aliyun.com/domestic/text/sign).
	//
	// - **3**: Registration successful. At least one sub-port carrier has returned a successful registration result, and the verified message delivery success rate meets expectations. Continue to monitor the delivery success rate.
	//
	// - **-1**: Registering. No registration result feedback has been received from the carrier. Wait until the signature registration status changes to Registered and pending verification before sending messages in batches. You can try sending messages by using this signature in small batches and multiple times to observe the delivery effect.
	//
	// - **-2**: Not registered. The reason may be that the current signature is not associated with a real-name qualification or the associated qualification information is incomplete. Modify the current qualification or edit the signature to bind it to another qualification and re-initiate the registration.
	//
	// For more information about signature real-name registration and recommended operations, see [More content and recommended operations for signature real-name registration](https://help.aliyun.com/document_detail/2873145.html).
	//
	// example:
	//
	// 0
	RegisterStatus *int32 `json:"RegisterStatus,omitempty" xml:"RegisterStatus,omitempty"`
	// The list of reasons for the registration status.
	RegisterStatusReasons []*GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons `json:"RegisterStatusReasons,omitempty" xml:"RegisterStatusReasons,omitempty" type:"Repeated"`
}

func (s GetSmsSignResponseBodySignIspRegisterDetailList) String() string {
	return dara.Prettify(s)
}

func (s GetSmsSignResponseBodySignIspRegisterDetailList) GoString() string {
	return s.String()
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) GetOperatorCode() *string {
	return s.OperatorCode
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) GetOperatorCompleteTime() *string {
	return s.OperatorCompleteTime
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) GetProductType() *string {
	return s.ProductType
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) GetRegisterStatus() *int32 {
	return s.RegisterStatus
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) GetRegisterStatusReasons() []*GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons {
	return s.RegisterStatusReasons
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) SetOperatorCode(v string) *GetSmsSignResponseBodySignIspRegisterDetailList {
	s.OperatorCode = &v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) SetOperatorCompleteTime(v string) *GetSmsSignResponseBodySignIspRegisterDetailList {
	s.OperatorCompleteTime = &v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) SetProductType(v string) *GetSmsSignResponseBodySignIspRegisterDetailList {
	s.ProductType = &v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) SetRegisterStatus(v int32) *GetSmsSignResponseBodySignIspRegisterDetailList {
	s.RegisterStatus = &v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) SetRegisterStatusReasons(v []*GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) *GetSmsSignResponseBodySignIspRegisterDetailList {
	s.RegisterStatusReasons = v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailList) Validate() error {
	if s.RegisterStatusReasons != nil {
		for _, item := range s.RegisterStatusReasons {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons struct {
	// The reason code for the registration status. Valid values:
	//
	// - **UNBINDING_QUA**: The signature is not associated with a qualification.
	//
	// - **BINDING_INCOMPLETE_QUA**: The associated qualification information is incomplete.
	//
	// - **NON_REGISTER**: Registration not initiated.
	//
	// - **REGISTERING**: The signature is being registered.
	//
	// - **DETECTING**: Detection not initiated or in progress.
	//
	// - **DETECT_SUCCESS**: Registration successful.
	//
	// - **QUALIFICATION_ERROR**: Qualification reason.
	//
	// - **SIGNATURE_ERROR**: Signature reason.
	//
	// - **SIGNATURE_QUALIFICATION_ERROR**: The relationship between the signature and the qualification does not match.
	//
	// - **ONE_CODE_MULTIPLE_SIGN**: Extension code reason.
	//
	// - **OTHERS_ERROR**: Other reasons.
	//
	// - **REGISTER_TIMEOUT**: Registration timed out.
	//
	// - **NO_SEND_RECORD**: The signature has no sending records for more than 6 months.
	//
	// - **EXT_CODE_RECYCLE**: The extension code is reclaimed.
	//
	// - **SUBPORT_RECYCLE**: The sub-port is regulated by the carrier.
	//
	// example:
	//
	// REGISTER_TIMEOUT
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
	// The list of reason descriptions. Zero or more reason descriptions may be returned. A returned reason code does not necessarily include a reason description.
	ReasonDescList []*string `json:"ReasonDescList,omitempty" xml:"ReasonDescList,omitempty" type:"Repeated"`
}

func (s GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) String() string {
	return dara.Prettify(s)
}

func (s GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) GoString() string {
	return s.String()
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) GetReasonDescList() []*string {
	return s.ReasonDescList
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) SetReasonCode(v string) *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons {
	s.ReasonCode = &v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) SetReasonDescList(v []*string) *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons {
	s.ReasonDescList = v
	return s
}

func (s *GetSmsSignResponseBodySignIspRegisterDetailListRegisterStatusReasons) Validate() error {
	return dara.Validate(s)
}
