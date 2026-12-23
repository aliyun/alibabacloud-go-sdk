// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModuleVersionCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDownloadUrl(v string) *GetModuleVersionCodeResponseBody
	GetDownloadUrl() *string
	SetRequestId(v string) *GetModuleVersionCodeResponseBody
	GetRequestId() *string
}

type GetModuleVersionCodeResponseBody struct {
	// The temporary download URL for the archive of the specified template version.
	//
	// example:
	//
	// http:xx
	DownloadUrl *string `json:"downloadUrl,omitempty" xml:"downloadUrl,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4759A6CA-4960-53FF-A1B5-AC45D3408994
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetModuleVersionCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetModuleVersionCodeResponseBody) GoString() string {
	return s.String()
}

func (s *GetModuleVersionCodeResponseBody) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetModuleVersionCodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetModuleVersionCodeResponseBody) SetDownloadUrl(v string) *GetModuleVersionCodeResponseBody {
	s.DownloadUrl = &v
	return s
}

func (s *GetModuleVersionCodeResponseBody) SetRequestId(v string) *GetModuleVersionCodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetModuleVersionCodeResponseBody) Validate() error {
	return dara.Validate(s)
}
