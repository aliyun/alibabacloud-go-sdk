// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBatchesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBatches(v []*DataIngestion) *ListBatchesResponseBody
	GetBatches() []*DataIngestion
	SetNextToken(v string) *ListBatchesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListBatchesResponseBody
	GetRequestId() *string
}

type ListBatchesResponseBody struct {
	// The list of batch tasks.
	Batches []*DataIngestion `json:"Batches,omitempty" xml:"Batches,omitempty" type:"Repeated"`
	// The pagination token.
	//
	// If the total number of files exceeds the value of MaxResults, this token is used for pagination. The list of file information is returned in lexicographical order starting from the NextToken value.
	//
	// Leave this parameter empty when you call this operation for the first time.
	//
	// example:
	//
	// MTIzNDU2Nzg6aW1tdGVzdDpleGFtcGxlYnVja2V0OmRhdGFzZXQwMDE6b3NzOi8vZXhhbXBsZWJ1Y2tldC9zYW1wbGVvYmplY3QxLmpw****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// FEDC9B1F-30F2-4C1F-8ED2-B7860187****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListBatchesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListBatchesResponseBody) GoString() string {
	return s.String()
}

func (s *ListBatchesResponseBody) GetBatches() []*DataIngestion {
	return s.Batches
}

func (s *ListBatchesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListBatchesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListBatchesResponseBody) SetBatches(v []*DataIngestion) *ListBatchesResponseBody {
	s.Batches = v
	return s
}

func (s *ListBatchesResponseBody) SetNextToken(v string) *ListBatchesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListBatchesResponseBody) SetRequestId(v string) *ListBatchesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListBatchesResponseBody) Validate() error {
	if s.Batches != nil {
		for _, item := range s.Batches {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
