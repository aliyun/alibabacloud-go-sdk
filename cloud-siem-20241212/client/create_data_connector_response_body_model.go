// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataConnectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataConnectorId(v string) *CreateDataConnectorResponseBody
	GetDataConnectorId() *string
	SetRequestId(v string) *CreateDataConnectorResponseBody
	GetRequestId() *string
}

type CreateDataConnectorResponseBody struct {
	// The ID of the data connector.
	//
	// example:
	//
	// dc-xxxxx
	DataConnectorId *string `json:"DataConnectorId,omitempty" xml:"DataConnectorId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 6276D891-*****-55B2-87B9-74D413F7****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateDataConnectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDataConnectorResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDataConnectorResponseBody) GetDataConnectorId() *string {
	return s.DataConnectorId
}

func (s *CreateDataConnectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDataConnectorResponseBody) SetDataConnectorId(v string) *CreateDataConnectorResponseBody {
	s.DataConnectorId = &v
	return s
}

func (s *CreateDataConnectorResponseBody) SetRequestId(v string) *CreateDataConnectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDataConnectorResponseBody) Validate() error {
	return dara.Validate(s)
}
