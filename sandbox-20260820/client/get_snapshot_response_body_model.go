// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSnapshotResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetSnapshotResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *GetSnapshotResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetSnapshotResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetSnapshotResponseBody
	GetRequestId() *string
	SetSnapshot(v *E2BSnapshot) *GetSnapshotResponseBody
	GetSnapshot() *E2BSnapshot
	SetSuccess(v bool) *GetSnapshotResponseBody
	GetSuccess() *bool
}

type GetSnapshotResponseBody struct {
	// The response code. The value is 200 if the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code. The value is 200 if the request is successful.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message. The value is success if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// B5AD8B54-4358-5F5B-ACAA-52F2016459C6
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The snapshot details.
	Snapshot *E2BSnapshot `json:"snapshot,omitempty" xml:"snapshot,omitempty"`
	// Indicates whether the request is successful. A value of false indicates that the request failed.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetSnapshotResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSnapshotResponseBody) GoString() string {
	return s.String()
}

func (s *GetSnapshotResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSnapshotResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetSnapshotResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSnapshotResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSnapshotResponseBody) GetSnapshot() *E2BSnapshot {
	return s.Snapshot
}

func (s *GetSnapshotResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetSnapshotResponseBody) SetCode(v string) *GetSnapshotResponseBody {
	s.Code = &v
	return s
}

func (s *GetSnapshotResponseBody) SetHttpStatusCode(v int32) *GetSnapshotResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetSnapshotResponseBody) SetMessage(v string) *GetSnapshotResponseBody {
	s.Message = &v
	return s
}

func (s *GetSnapshotResponseBody) SetRequestId(v string) *GetSnapshotResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSnapshotResponseBody) SetSnapshot(v *E2BSnapshot) *GetSnapshotResponseBody {
	s.Snapshot = v
	return s
}

func (s *GetSnapshotResponseBody) SetSuccess(v bool) *GetSnapshotResponseBody {
	s.Success = &v
	return s
}

func (s *GetSnapshotResponseBody) Validate() error {
	if s.Snapshot != nil {
		if err := s.Snapshot.Validate(); err != nil {
			return err
		}
	}
	return nil
}
