// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChunkMediaUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetChunkMediaUrlResponseBody
	GetCode() *string
	SetData(v *GetChunkMediaUrlResponseBodyData) *GetChunkMediaUrlResponseBody
	GetData() *GetChunkMediaUrlResponseBodyData
	SetHttpStatusCode(v int32) *GetChunkMediaUrlResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetChunkMediaUrlResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetChunkMediaUrlResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetChunkMediaUrlResponseBody
	GetSuccess() *bool
}

type GetChunkMediaUrlResponseBody struct {
	// The result code of the request. Returns SUCCESS if the request is successful, or the corresponding error code if the request fails.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The media download information returned when the request is successful, including the signed download URL, URL expiration time, and MIME type of the media file.
	Data *GetChunkMediaUrlResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code of the request. Returns 200 if the request is successful.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The description of the request result. Returns success if the request is successful, or an error message if the request fails.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request. Provide this ID when you troubleshoot issues.
	//
	// example:
	//
	// A23AD6DE-D1F6-54D7-B3C6-7E0653A61D5C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the download URL is successfully obtained. A value of true indicates success, and a value of false indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetChunkMediaUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetChunkMediaUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetChunkMediaUrlResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetChunkMediaUrlResponseBody) GetData() *GetChunkMediaUrlResponseBodyData {
	return s.Data
}

func (s *GetChunkMediaUrlResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetChunkMediaUrlResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetChunkMediaUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetChunkMediaUrlResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetChunkMediaUrlResponseBody) SetCode(v string) *GetChunkMediaUrlResponseBody {
	s.Code = &v
	return s
}

func (s *GetChunkMediaUrlResponseBody) SetData(v *GetChunkMediaUrlResponseBodyData) *GetChunkMediaUrlResponseBody {
	s.Data = v
	return s
}

func (s *GetChunkMediaUrlResponseBody) SetHttpStatusCode(v int32) *GetChunkMediaUrlResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetChunkMediaUrlResponseBody) SetMessage(v string) *GetChunkMediaUrlResponseBody {
	s.Message = &v
	return s
}

func (s *GetChunkMediaUrlResponseBody) SetRequestId(v string) *GetChunkMediaUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetChunkMediaUrlResponseBody) SetSuccess(v bool) *GetChunkMediaUrlResponseBody {
	s.Success = &v
	return s
}

func (s *GetChunkMediaUrlResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetChunkMediaUrlResponseBodyData struct {
	// The MIME type of the downloaded file. The value is image/png for images and representative video frames, audio/mp4 for audio clips, and video/mp4 for video clips.
	//
	// example:
	//
	// image/png
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// The expiration time of the download URL in RFC 3339 format. The trailing Z indicates the UTC time zone. The URL is valid for up to 15 minutes from the time it is signed. After the URL expires, call this operation again with a valid mediaToken.
	//
	// example:
	//
	// 2026-12-16T02:15:00Z
	ExpiresAt *string `json:"expiresAt,omitempty" xml:"expiresAt,omitempty"`
	// The temporary signed URL of the media file. Send an HTTPS GET request by using the full URL and retain all signature parameters. The bandwidth limit for each download connection is 1 MB/s. Do not publicly share or persistently store this URL.
	//
	// example:
	//
	// https://example.com/media/frame.png?x-oss-signature=****
	MediaUrl *string `json:"mediaUrl,omitempty" xml:"mediaUrl,omitempty"`
}

func (s GetChunkMediaUrlResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetChunkMediaUrlResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetChunkMediaUrlResponseBodyData) GetContentType() *string {
	return s.ContentType
}

func (s *GetChunkMediaUrlResponseBodyData) GetExpiresAt() *string {
	return s.ExpiresAt
}

func (s *GetChunkMediaUrlResponseBodyData) GetMediaUrl() *string {
	return s.MediaUrl
}

func (s *GetChunkMediaUrlResponseBodyData) SetContentType(v string) *GetChunkMediaUrlResponseBodyData {
	s.ContentType = &v
	return s
}

func (s *GetChunkMediaUrlResponseBodyData) SetExpiresAt(v string) *GetChunkMediaUrlResponseBodyData {
	s.ExpiresAt = &v
	return s
}

func (s *GetChunkMediaUrlResponseBodyData) SetMediaUrl(v string) *GetChunkMediaUrlResponseBodyData {
	s.MediaUrl = &v
	return s
}

func (s *GetChunkMediaUrlResponseBodyData) Validate() error {
	return dara.Validate(s)
}
