// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteAgentFilesHeaders interface {
	dara.Model
	String() string
	GoString() string
	SetCommonHeaders(v map[string]*string) *BatchDeleteAgentFilesHeaders
	GetCommonHeaders() map[string]*string
	SetIdempotencyKey(v string) *BatchDeleteAgentFilesHeaders
	GetIdempotencyKey() *string
}

type BatchDeleteAgentFilesHeaders struct {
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

func (s BatchDeleteAgentFilesHeaders) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesHeaders) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesHeaders) GetCommonHeaders() map[string]*string {
	return s.CommonHeaders
}

func (s *BatchDeleteAgentFilesHeaders) GetIdempotencyKey() *string {
	return s.IdempotencyKey
}

func (s *BatchDeleteAgentFilesHeaders) SetCommonHeaders(v map[string]*string) *BatchDeleteAgentFilesHeaders {
	s.CommonHeaders = v
	return s
}

func (s *BatchDeleteAgentFilesHeaders) SetIdempotencyKey(v string) *BatchDeleteAgentFilesHeaders {
	s.IdempotencyKey = &v
	return s
}

func (s *BatchDeleteAgentFilesHeaders) Validate() error {
	return dara.Validate(s)
}
