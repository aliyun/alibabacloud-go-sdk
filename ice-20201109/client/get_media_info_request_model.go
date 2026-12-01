// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthTimeout(v int64) *GetMediaInfoRequest
	GetAuthTimeout() *int64
	SetInputURL(v string) *GetMediaInfoRequest
	GetInputURL() *string
	SetMediaId(v string) *GetMediaInfoRequest
	GetMediaId() *string
	SetOutputType(v string) *GetMediaInfoRequest
	GetOutputType() *string
	SetReturnDetailedInfo(v string) *GetMediaInfoRequest
	GetReturnDetailedInfo() *string
}

type GetMediaInfoRequest struct {
	// The expiration time of the returned file signature, in seconds.
	//
	// example:
	//
	// 3600
	AuthTimeout *int64 `json:"AuthTimeout,omitempty" xml:"AuthTimeout,omitempty"`
	// The URL of the media asset to be queried in the corresponding system. The media asset must be registered in the IMS content library and attached to an IMS media ID before use.
	//
	// - OSS URLs: Two formats are supported:
	//
	// http(s)://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4 or
	//
	// oss://example-bucket/example.mp4. In this format, the default OSS region is the same as the service registration area.
	//
	// example:
	//
	// http://example-bucket.oss-cn-shanghai.aliyuncs.com/example.mp4
	InputURL *string `json:"InputURL,omitempty" xml:"InputURL,omitempty"`
	// The IMS media asset ID. If this parameter is empty, InputURL must be specified.
	//
	// example:
	//
	// ****20b48fb04483915d4f2cd8ac****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The type of the media asset file URL returned in the response. Valid values:
	//
	// - oss: Returns an OSS URL. This is the default value.
	//
	// - cdn: Returns a CDN URL. A CDN URL is returned only when the media asset is imported from ApsaraVideo VOD and an accelerated domain name is configured in ApsaraVideo VOD.
	//
	// example:
	//
	// cdn
	OutputType *string `json:"OutputType,omitempty" xml:"OutputType,omitempty"`
	// Specifies whether to return detailed information for the corresponding media asset fields. Supported fields:
	//
	// AiRoughData.StandardSmartTagJob: Specifies whether to return detailed tagging results if the media asset has been submitted for tag analysis.
	//
	// - Default value: false. The task result is returned as a URL.
	//
	// - true: The task result is returned as text.
	//
	// example:
	//
	// {"AiRoughData.StandardSmartTagJob": false}
	ReturnDetailedInfo *string `json:"ReturnDetailedInfo,omitempty" xml:"ReturnDetailedInfo,omitempty"`
}

func (s GetMediaInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMediaInfoRequest) GoString() string {
	return s.String()
}

func (s *GetMediaInfoRequest) GetAuthTimeout() *int64 {
	return s.AuthTimeout
}

func (s *GetMediaInfoRequest) GetInputURL() *string {
	return s.InputURL
}

func (s *GetMediaInfoRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *GetMediaInfoRequest) GetOutputType() *string {
	return s.OutputType
}

func (s *GetMediaInfoRequest) GetReturnDetailedInfo() *string {
	return s.ReturnDetailedInfo
}

func (s *GetMediaInfoRequest) SetAuthTimeout(v int64) *GetMediaInfoRequest {
	s.AuthTimeout = &v
	return s
}

func (s *GetMediaInfoRequest) SetInputURL(v string) *GetMediaInfoRequest {
	s.InputURL = &v
	return s
}

func (s *GetMediaInfoRequest) SetMediaId(v string) *GetMediaInfoRequest {
	s.MediaId = &v
	return s
}

func (s *GetMediaInfoRequest) SetOutputType(v string) *GetMediaInfoRequest {
	s.OutputType = &v
	return s
}

func (s *GetMediaInfoRequest) SetReturnDetailedInfo(v string) *GetMediaInfoRequest {
	s.ReturnDetailedInfo = &v
	return s
}

func (s *GetMediaInfoRequest) Validate() error {
	return dara.Validate(s)
}
