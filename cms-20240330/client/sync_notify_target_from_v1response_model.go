// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncNotifyTargetFromV1Response interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SyncNotifyTargetFromV1Response
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SyncNotifyTargetFromV1Response
	GetStatusCode() *int32
	SetBody(v *SyncNotifyTargetFromV1ResponseBody) *SyncNotifyTargetFromV1Response
	GetBody() *SyncNotifyTargetFromV1ResponseBody
}

type SyncNotifyTargetFromV1Response struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SyncNotifyTargetFromV1ResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SyncNotifyTargetFromV1Response) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1Response) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1Response) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SyncNotifyTargetFromV1Response) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SyncNotifyTargetFromV1Response) GetBody() *SyncNotifyTargetFromV1ResponseBody {
	return s.Body
}

func (s *SyncNotifyTargetFromV1Response) SetHeaders(v map[string]*string) *SyncNotifyTargetFromV1Response {
	s.Headers = v
	return s
}

func (s *SyncNotifyTargetFromV1Response) SetStatusCode(v int32) *SyncNotifyTargetFromV1Response {
	s.StatusCode = &v
	return s
}

func (s *SyncNotifyTargetFromV1Response) SetBody(v *SyncNotifyTargetFromV1ResponseBody) *SyncNotifyTargetFromV1Response {
	s.Body = v
	return s
}

func (s *SyncNotifyTargetFromV1Response) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
