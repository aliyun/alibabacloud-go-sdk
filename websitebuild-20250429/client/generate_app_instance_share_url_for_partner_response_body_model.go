// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateAppInstanceShareUrlForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetModule(v *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) *GenerateAppInstanceShareUrlForPartnerResponseBody
	GetModule() *GenerateAppInstanceShareUrlForPartnerResponseBodyModule
	SetRequestId(v string) *GenerateAppInstanceShareUrlForPartnerResponseBody
	GetRequestId() *string
}

type GenerateAppInstanceShareUrlForPartnerResponseBody struct {
	// The build status, original publish order ID, and conditionally returned share result of the PC share preview.
	Module *GenerateAppInstanceShareUrlForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The unique identifier of the current OpenAPI request, which is used to troubleshoot the call result.
	//
	// example:
	//
	// 4F795B1E-6214-4B2F-8D98-308C1CD0A6DA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GenerateAppInstanceShareUrlForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GenerateAppInstanceShareUrlForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBody) GetModule() *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	return s.Module
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBody) SetModule(v *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) *GenerateAppInstanceShareUrlForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBody) SetRequestId(v string) *GenerateAppInstanceShareUrlForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GenerateAppInstanceShareUrlForPartnerResponseBodyModule struct {
	// Returned only when the status is READY. The expiration time of the share URL, which is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1797436800000
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The build failure description returned when the status is FAILED. You can use this description to provide feedback to the customer about the failure.
	//
	// example:
	//
	// The current preview build failed. Generate the share preview again
	FailureReason *string `json:"FailureReason,omitempty" xml:"FailureReason,omitempty"`
	// The publish order ID of the current PC preview. Use this ID and the BizId of the same site to continue querying during the build process.
	//
	// example:
	//
	// 801234567890123456
	PublishOrderId *int64 `json:"PublishOrderId,omitempty" xml:"PublishOrderId,omitempty"`
	// Returned only when the status is READY. The complete PC build preview URL that contains the access token. Protect the access URL and token, and do not write them to logs.
	//
	// example:
	//
	// https://preview.example.com/build/801234567890123456?token=demo-only
	ShareUrl *string `json:"ShareUrl,omitempty" xml:"ShareUrl,omitempty"`
	// The build status. PUBLISHING indicates that the build is still in progress and you should continue to query by using the original ID. READY indicates that the preview is ready to be shared. FAILED indicates that the current build failed and you can read FailureReason for details.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Returned only when the status is READY. The temporary share short URL that points to the same build preview.
	//
	// example:
	//
	// https://share.example.com/p/7qQ92mn
	TempShortUrl *string `json:"TempShortUrl,omitempty" xml:"TempShortUrl,omitempty"`
}

func (s GenerateAppInstanceShareUrlForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GetFailureReason() *string {
	return s.FailureReason
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GetPublishOrderId() *int64 {
	return s.PublishOrderId
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GetShareUrl() *string {
	return s.ShareUrl
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) GetTempShortUrl() *string {
	return s.TempShortUrl
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) SetExpireTime(v int64) *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	s.ExpireTime = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) SetFailureReason(v string) *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	s.FailureReason = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) SetPublishOrderId(v int64) *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	s.PublishOrderId = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) SetShareUrl(v string) *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	s.ShareUrl = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) SetStatus(v string) *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	s.Status = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) SetTempShortUrl(v string) *GenerateAppInstanceShareUrlForPartnerResponseBodyModule {
	s.TempShortUrl = &v
	return s
}

func (s *GenerateAppInstanceShareUrlForPartnerResponseBodyModule) Validate() error {
	return dara.Validate(s)
}
