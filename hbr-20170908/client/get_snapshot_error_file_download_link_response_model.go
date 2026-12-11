// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSnapshotErrorFileDownloadLinkResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSnapshotErrorFileDownloadLinkResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSnapshotErrorFileDownloadLinkResponse
	GetStatusCode() *int32
	SetBody(v *GetSnapshotErrorFileDownloadLinkResponseBody) *GetSnapshotErrorFileDownloadLinkResponse
	GetBody() *GetSnapshotErrorFileDownloadLinkResponseBody
}

type GetSnapshotErrorFileDownloadLinkResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSnapshotErrorFileDownloadLinkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSnapshotErrorFileDownloadLinkResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSnapshotErrorFileDownloadLinkResponse) GoString() string {
	return s.String()
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) GetBody() *GetSnapshotErrorFileDownloadLinkResponseBody {
	return s.Body
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) SetHeaders(v map[string]*string) *GetSnapshotErrorFileDownloadLinkResponse {
	s.Headers = v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) SetStatusCode(v int32) *GetSnapshotErrorFileDownloadLinkResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) SetBody(v *GetSnapshotErrorFileDownloadLinkResponseBody) *GetSnapshotErrorFileDownloadLinkResponse {
	s.Body = v
	return s
}

func (s *GetSnapshotErrorFileDownloadLinkResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
