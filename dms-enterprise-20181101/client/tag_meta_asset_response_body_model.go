// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTagMetaAssetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *TagMetaAssetResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *TagMetaAssetResponseBody
	GetErrorMessage() *string
	SetRequestId(v string) *TagMetaAssetResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TagMetaAssetResponseBody
	GetSuccess() *bool
}

type TagMetaAssetResponseBody struct {
	// The error code returned when a request exception occurs.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0C1CB646-1DE4-4AD0-B4A4-7D47DD52E931
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s TagMetaAssetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TagMetaAssetResponseBody) GoString() string {
	return s.String()
}

func (s *TagMetaAssetResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *TagMetaAssetResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *TagMetaAssetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TagMetaAssetResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TagMetaAssetResponseBody) SetErrorCode(v string) *TagMetaAssetResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *TagMetaAssetResponseBody) SetErrorMessage(v string) *TagMetaAssetResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *TagMetaAssetResponseBody) SetRequestId(v string) *TagMetaAssetResponseBody {
	s.RequestId = &v
	return s
}

func (s *TagMetaAssetResponseBody) SetSuccess(v bool) *TagMetaAssetResponseBody {
	s.Success = &v
	return s
}

func (s *TagMetaAssetResponseBody) Validate() error {
	return dara.Validate(s)
}
