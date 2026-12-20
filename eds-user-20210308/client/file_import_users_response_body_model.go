// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFileImportUsersResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBatchNo(v int64) *FileImportUsersResponseBody
	GetBatchNo() *int64
	SetRequestId(v string) *FileImportUsersResponseBody
	GetRequestId() *string
}

type FileImportUsersResponseBody struct {
	// The batch number of the current user import.
	//
	// example:
	//
	// 1000123456789012
	BatchNo *int64 `json:"BatchNo,omitempty" xml:"BatchNo,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s FileImportUsersResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FileImportUsersResponseBody) GoString() string {
	return s.String()
}

func (s *FileImportUsersResponseBody) GetBatchNo() *int64 {
	return s.BatchNo
}

func (s *FileImportUsersResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FileImportUsersResponseBody) SetBatchNo(v int64) *FileImportUsersResponseBody {
	s.BatchNo = &v
	return s
}

func (s *FileImportUsersResponseBody) SetRequestId(v string) *FileImportUsersResponseBody {
	s.RequestId = &v
	return s
}

func (s *FileImportUsersResponseBody) Validate() error {
	return dara.Validate(s)
}
