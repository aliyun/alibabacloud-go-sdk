// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataSetRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateDataSetRecordRequest
	GetClientToken() *string
	SetDataSetId(v string) *CreateDataSetRecordRequest
	GetDataSetId() *string
	SetDataSetRecordValues(v string) *CreateDataSetRecordRequest
	GetDataSetRecordValues() *string
	SetLang(v string) *CreateDataSetRecordRequest
	GetLang() *string
}

type CreateDataSetRecordRequest struct {
	// The optional request token. The operation checks for duplicate records based on the primary key of the dataset.
	//
	// example:
	//
	// tf-t0-3-create-record
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the dataset to which the record is written.
	//
	// This parameter is required.
	//
	// example:
	//
	// dataset-demo
	DataSetId *string `json:"DataSetId,omitempty" xml:"DataSetId,omitempty"`
	// The JSON object string, which must contain the primary key field of the dataset and its value.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"key":"tf-t0-3-record","value":"demo"}
	DataSetRecordValues *string `json:"DataSetRecordValues,omitempty" xml:"DataSetRecordValues,omitempty"`
	// The language type. Valid values: zh (Chinese) and en (English).
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s CreateDataSetRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataSetRecordRequest) GoString() string {
	return s.String()
}

func (s *CreateDataSetRecordRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDataSetRecordRequest) GetDataSetId() *string {
	return s.DataSetId
}

func (s *CreateDataSetRecordRequest) GetDataSetRecordValues() *string {
	return s.DataSetRecordValues
}

func (s *CreateDataSetRecordRequest) GetLang() *string {
	return s.Lang
}

func (s *CreateDataSetRecordRequest) SetClientToken(v string) *CreateDataSetRecordRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDataSetRecordRequest) SetDataSetId(v string) *CreateDataSetRecordRequest {
	s.DataSetId = &v
	return s
}

func (s *CreateDataSetRecordRequest) SetDataSetRecordValues(v string) *CreateDataSetRecordRequest {
	s.DataSetRecordValues = &v
	return s
}

func (s *CreateDataSetRecordRequest) SetLang(v string) *CreateDataSetRecordRequest {
	s.Lang = &v
	return s
}

func (s *CreateDataSetRecordRequest) Validate() error {
	return dara.Validate(s)
}
