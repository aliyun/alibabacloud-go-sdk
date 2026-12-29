// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTranslatedFileUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetTranslatedFileUrlResponseBody
	GetCode() *string
	SetData(v *GetTranslatedFileUrlResponseBodyData) *GetTranslatedFileUrlResponseBody
	GetData() *GetTranslatedFileUrlResponseBodyData
	SetMessage(v string) *GetTranslatedFileUrlResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetTranslatedFileUrlResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetTranslatedFileUrlResponseBody
	GetSuccess() *bool
}

type GetTranslatedFileUrlResponseBody struct {
	// The return code.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The business data.
	Data *GetTranslatedFileUrlResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The return message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 18D108E8-9625-5A26-BF0C-23EA0A2646B3
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetTranslatedFileUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetTranslatedFileUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetTranslatedFileUrlResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetTranslatedFileUrlResponseBody) GetData() *GetTranslatedFileUrlResponseBodyData {
	return s.Data
}

func (s *GetTranslatedFileUrlResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetTranslatedFileUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetTranslatedFileUrlResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetTranslatedFileUrlResponseBody) SetCode(v string) *GetTranslatedFileUrlResponseBody {
	s.Code = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBody) SetData(v *GetTranslatedFileUrlResponseBodyData) *GetTranslatedFileUrlResponseBody {
	s.Data = v
	return s
}

func (s *GetTranslatedFileUrlResponseBody) SetMessage(v string) *GetTranslatedFileUrlResponseBody {
	s.Message = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBody) SetRequestId(v string) *GetTranslatedFileUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBody) SetSuccess(v bool) *GetTranslatedFileUrlResponseBody {
	s.Success = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetTranslatedFileUrlResponseBodyData struct {
	// The file download URL.
	//
	// example:
	//
	// https://gtm-translate-service-prod.oss-cn-zhangjiakou.aliyuncs.com/translations/replaced/a_file_992736840.pptx?Expires=1782738716&OSSAccessKeyId=STS.NZm6TgFWU2sgpBxs2UD154B9w&Signature=uPORIIsYjiwRFzoyNUN8Htnwdfc%3D&security-token=CAIS3gJ1q6Ft5B2yfSjIr5nYfe7Tq4h0hbGMcmTJlzIASL4Z24eSlTz2IHhMf3FtAuwft%2FU0mWFW7foSlrp6SJtIXleCZtF94oxN9h2gb4fb4woBanWd08%2FLI3OaLjKm9u2wCryLYbGwU%2FOpbE%2B%2B5U0X6LDmdDKkckW4OJmS8%2FBOZcgWWQ%2FKBlgvRq0hRG1YpdQdKGHaONu0LxfumRCwNkdzvRdmgm4NgsbWgO%2Fks0OC1ACnmrdM%2FdupesL0MPMBZskvD42Hu8VtbbfE3SJq7BxHybx7lqQs%2B02c5onGWwQKv0zfYrGJo4M0cF9jLqcmHutYtvH6jvlxpuGWjInt1RdGMKRHXj7YAZy63dDYCHRtm2ect12R0R3spTPvXvGd22tMCfkrqw7Ahz2PACvRGM5dh0AbW042tZHwaHNHYcJrPu9YH1QLobvGc7TkCSYBIdG7lRJ8EPtayyu0U3F2gASJGhqAATkIHCzHZWyr%2F8WJFcinsIxuI8iYoH3pOTZ2HJgDW38Zbu0NqMZmH%2BbRahVPiN7s4ckYmF50hCbgXt%2BdD9R6jB%2BkNufrVtN%2FAVgRMLOeEn2FZF0CCLlyjaIqq8QIxaPpDSLxpV6wZSh5enenoKm%2B1wunWRdd0gwG03k%2F4RCcDbb%2FIAA%3D
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The expiration time. Unit: milliseconds.
	//
	// example:
	//
	// 1774147442
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The name of the file.
	//
	// example:
	//
	// translated_a_file.pptx
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The ASS file name.
	//
	// example:
	//
	// source (16).ass
	SubtitleAssFileName *string `json:"SubtitleAssFileName,omitempty" xml:"SubtitleAssFileName,omitempty"`
	// The ASS download URL.
	//
	// example:
	//
	// https://gtm-translate-service-pre.oss-cn-zhangjiakou.aliyuncs.com/video-translate/subtitle/vt-51870/final.ass?Expires=1798536698&OSSAccessKeyId=STS.jq4DD8Z67V6VgPgHXU3duaCZP&Signature=9IBfMv5Qa09uwTtGGMJWixsUBD0%3D&response-content-disposition=attachment%3B%20filename%3D%22%3D%3FUTF-8%3FQ%3Fsource_%2816%29.ass%3F%3D%22%3B%20filename%2A%3DUTF-8%27%27source%2520%252816%2529.ass&security-token=CAIS4AJ1q6Ft5B2yfSjIi7KBD%2F6Mt%2BkW4fS9ZXbWrFgAP%2BtZjobxsjz2IHhMf3FtAuwft%2FU0mWFW7foSlrp6SJtIXleCZtF94oxN9h2gb4fb43IaZUDA1M%2FLI3OaLjKm9u2wCryLYbGwU%2FOpbE%2B%2B5U0X6LDmdDKkckW4OJmS8%2FBOZcgWWQ%2FKBlgvRq0hRG1YpdQdKGHaONu0LxfumRCwNkdzvRdmgm4NgsbWgO%2Fks0OC1ACnmrdM%2FdupesL0MPMBZskvD42Hu8VtbbfE3SJq7BxHybx7lqQs%2B02c5onGWwQKv0zfYrGJo4M0cF9jLqcmHutYtvH6jvlxpuGWjInt1RdGMKRHXj7YAZy63dDYCHRtm2ect12R0R3upTPvXvGd22tMCfnLKtSLbj%2FAUkhq%2FxoRZDvsOJGp8k7co%2FvTJGN9OGj%2FMHO0DrgBNCNbzrF2rmTzOlx7RXREhChzX0JSE8q%2BGsduGoABDVEFSVpy9q1767pcyiwTgM%2FAnr34kF%2FJgKs0YHBXX%2BK%2F4Pmp7ETg1kx0ctlN%2FTfkDON9qJpslG88aDodJ8UG0vAavX0jMac15lyc9PRXX3ejYTPl%2Fn2Q3C6wDkf6f68Sbui3ruCPLy%2FbK3ZZmWHi1hbXCWGNWg%2FHq1ZOa%2BzUclUgAA%3D%3D
	SubtitleAssUrl *string `json:"SubtitleAssUrl,omitempty" xml:"SubtitleAssUrl,omitempty"`
	// The SRT file name.
	//
	// example:
	//
	// source (16).srt
	SubtitleSrtFileName *string `json:"SubtitleSrtFileName,omitempty" xml:"SubtitleSrtFileName,omitempty"`
	// The SRT download URL.
	//
	// example:
	//
	// https://gtm-translate-service-pre.oss-cn-zhangjiakou.aliyuncs.com/video-translate/subtitle/vt-51870/final.srt?Expires=1798536698&OSSAccessKeyId=STS.jq4DD8Z67V6VgPgHXU3duaCZP&Signature=ZFT%2BfM4%2Be0RVAgdHMqD4LStbFG0%3D&response-content-disposition=attachment%3B%20filename%3D%22%3D%3FUTF-8%3FQ%3Fsource_%2816%29.srt%3F%3D%22%3B%20filename%2A%3DUTF-8%27%27source%2520%252816%2529.srt&security-token=CAIS4AJ1q6Ft5B2yfSjIi7KBD%2F6Mt%2BkW4fS9ZXbWrFgAP%2BtZjobxsjz2IHhMf3FtAuwft%2FU0mWFW7foSlrp6SJtIXleCZtF94oxN9h2gb4fb43IaZUDA1M%2FLI3OaLjKm9u2wCryLYbGwU%2FOpbE%2B%2B5U0X6LDmdDKkckW4OJmS8%2FBOZcgWWQ%2FKBlgvRq0hRG1YpdQdKGHaONu0LxfumRCwNkdzvRdmgm4NgsbWgO%2Fks0OC1ACnmrdM%2FdupesL0MPMBZskvD42Hu8VtbbfE3SJq7BxHybx7lqQs%2B02c5onGWwQKv0zfYrGJo4M0cF9jLqcmHutYtvH6jvlxpuGWjInt1RdGMKRHXj7YAZy63dDYCHRtm2ect12R0R3upTPvXvGd22tMCfnLKtSLbj%2FAUkhq%2FxoRZDvsOJGp8k7co%2FvTJGN9OGj%2FMHO0DrgBNCNbzrF2rmTzOlx7RXREhChzX0JSE8q%2BGsduGoABDVEFSVpy9q1767pcyiwTgM%2FAnr34kF%2FJgKs0YHBXX%2BK%2F4Pmp7ETg1kx0ctlN%2FTfkDON9qJpslG88aDodJ8UG0vAavX0jMac15lyc9PRXX3ejYTPl%2Fn2Q3C6wDkf6f68Sbui3ruCPLy%2FbK3ZZmWHi1hbXCWGNWg%2FHq1ZOa%2BzUclUgAA%3D%3D
	SubtitleSrtUrl *string `json:"SubtitleSrtUrl,omitempty" xml:"SubtitleSrtUrl,omitempty"`
	// Indicates whether credits need to be topped up. A value of true indicates that the balance is insufficient during freezing. A value of false indicates that the download URL of the translated file is successfully obtained.
	TopUpRequired *bool `json:"TopUpRequired,omitempty" xml:"TopUpRequired,omitempty"`
}

func (s GetTranslatedFileUrlResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetTranslatedFileUrlResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetTranslatedFileUrlResponseBodyData) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetTranslatedFileUrlResponseBodyData) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *GetTranslatedFileUrlResponseBodyData) GetFileName() *string {
	return s.FileName
}

func (s *GetTranslatedFileUrlResponseBodyData) GetSubtitleAssFileName() *string {
	return s.SubtitleAssFileName
}

func (s *GetTranslatedFileUrlResponseBodyData) GetSubtitleAssUrl() *string {
	return s.SubtitleAssUrl
}

func (s *GetTranslatedFileUrlResponseBodyData) GetSubtitleSrtFileName() *string {
	return s.SubtitleSrtFileName
}

func (s *GetTranslatedFileUrlResponseBodyData) GetSubtitleSrtUrl() *string {
	return s.SubtitleSrtUrl
}

func (s *GetTranslatedFileUrlResponseBodyData) GetTopUpRequired() *bool {
	return s.TopUpRequired
}

func (s *GetTranslatedFileUrlResponseBodyData) SetDownloadUrl(v string) *GetTranslatedFileUrlResponseBodyData {
	s.DownloadUrl = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetExpireTime(v int64) *GetTranslatedFileUrlResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetFileName(v string) *GetTranslatedFileUrlResponseBodyData {
	s.FileName = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetSubtitleAssFileName(v string) *GetTranslatedFileUrlResponseBodyData {
	s.SubtitleAssFileName = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetSubtitleAssUrl(v string) *GetTranslatedFileUrlResponseBodyData {
	s.SubtitleAssUrl = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetSubtitleSrtFileName(v string) *GetTranslatedFileUrlResponseBodyData {
	s.SubtitleSrtFileName = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetSubtitleSrtUrl(v string) *GetTranslatedFileUrlResponseBodyData {
	s.SubtitleSrtUrl = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) SetTopUpRequired(v bool) *GetTranslatedFileUrlResponseBodyData {
	s.TopUpRequired = &v
	return s
}

func (s *GetTranslatedFileUrlResponseBodyData) Validate() error {
	return dara.Validate(s)
}
