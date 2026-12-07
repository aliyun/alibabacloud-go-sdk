// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentFilesHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *DeleteAgentFilesHeaders
	GetCommonHeaders() map[string]*string
	SetIdempotencyKey(v string) *DeleteAgentFilesHeaders
	GetIdempotencyKey() *string
}

type DeleteAgentFilesHeaders struct {
	CommonHeaders map[string]*string `json:"commonHeaders,omitempty" xml:"commonHeaders,omitempty"`
	// The idempotency key for this operation. When retrying a timed-out request, reuse the original key and parameters.
	//
	// This parameter is required.
	//
	// example:
	//
	// file-op-01
	IdempotencyKey *string `json:"Idempotency-Key,omitempty" xml:"Idempotency-Key,omitempty"`
}

func (s DeleteAgentFilesHeaders) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesHeaders) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *DeleteAgentFilesHeaders) GetIdempotencyKey() *string {
	return s.IdempotencyKey
}

func (s *DeleteAgentFilesHeaders) SetCommonHeaders(v map[string]*string) *DeleteAgentFilesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *DeleteAgentFilesHeaders) SetIdempotencyKey(v string) *DeleteAgentFilesHeaders {
	s.IdempotencyKey = &v
	return s
}

func (s *DeleteAgentFilesHeaders) Validate() error {
	return dara.Validate(s)
}
