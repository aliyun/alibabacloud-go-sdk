// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieArtifactDownloadUrlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExpire(v int64) *GetLoopieArtifactDownloadUrlResponseBody
	GetExpire() *int64
	SetRequestId(v string) *GetLoopieArtifactDownloadUrlResponseBody
	GetRequestId() *string
	SetUrl(v string) *GetLoopieArtifactDownloadUrlResponseBody
	GetUrl() *string
}

type GetLoopieArtifactDownloadUrlResponseBody struct {
	// The expiration time of the download URL. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1796115900
	Expire *int64 `json:"expire,omitempty" xml:"expire,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 7B6B5D4C-3F28-4AE2-9BCF-98B4A7A3C211
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The signed temporary download URL. Use the URL within its validity period and keep it secure to prevent leakage.
	//
	// example:
	//
	// https://example-bucket.oss-cn-beijing.aliyuncs.com/threads/thread-abc123/report.md?Expires=1796115900&Signature=****
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetLoopieArtifactDownloadUrlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieArtifactDownloadUrlResponseBody) GoString() string {
	return s.String()
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) GetExpire() *int64 {
	return s.Expire
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) GetUrl() *string {
	return s.Url
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) SetExpire(v int64) *GetLoopieArtifactDownloadUrlResponseBody {
	s.Expire = &v
	return s
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) SetRequestId(v string) *GetLoopieArtifactDownloadUrlResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) SetUrl(v string) *GetLoopieArtifactDownloadUrlResponseBody {
	s.Url = &v
	return s
}

func (s *GetLoopieArtifactDownloadUrlResponseBody) Validate() error {
	return dara.Validate(s)
}
