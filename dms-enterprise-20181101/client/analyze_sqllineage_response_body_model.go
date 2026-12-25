// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAnalyzeSQLLineageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *AnalyzeSQLLineageResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *AnalyzeSQLLineageResponseBody
	GetErrorMessage() *string
	SetLineageResult(v *AnalyzeSQLLineageResponseBodyLineageResult) *AnalyzeSQLLineageResponseBody
	GetLineageResult() *AnalyzeSQLLineageResponseBodyLineageResult
	SetRequestId(v string) *AnalyzeSQLLineageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AnalyzeSQLLineageResponseBody
	GetSuccess() *bool
}

type AnalyzeSQLLineageResponseBody struct {
	// The error code.
	//
	// example:
	//
	// UnknownError
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned if the request fails.
	//
	// example:
	//
	// UnknownError
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The result set of the SQL lineage relationships.
	LineageResult *AnalyzeSQLLineageResponseBodyLineageResult `json:"LineageResult,omitempty" xml:"LineageResult,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// B4B07137-F6AE-4756-8474-7F92BB6C4E04
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// - **true**: The request was successful.
	//
	// - **false**: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AnalyzeSQLLineageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AnalyzeSQLLineageResponseBody) GoString() string {
	return s.String()
}

func (s *AnalyzeSQLLineageResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *AnalyzeSQLLineageResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *AnalyzeSQLLineageResponseBody) GetLineageResult() *AnalyzeSQLLineageResponseBodyLineageResult {
	return s.LineageResult
}

func (s *AnalyzeSQLLineageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AnalyzeSQLLineageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AnalyzeSQLLineageResponseBody) SetErrorCode(v string) *AnalyzeSQLLineageResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBody) SetErrorMessage(v string) *AnalyzeSQLLineageResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBody) SetLineageResult(v *AnalyzeSQLLineageResponseBodyLineageResult) *AnalyzeSQLLineageResponseBody {
	s.LineageResult = v
	return s
}

func (s *AnalyzeSQLLineageResponseBody) SetRequestId(v string) *AnalyzeSQLLineageResponseBody {
	s.RequestId = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBody) SetSuccess(v bool) *AnalyzeSQLLineageResponseBody {
	s.Success = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBody) Validate() error {
	if s.LineageResult != nil {
		if err := s.LineageResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AnalyzeSQLLineageResponseBodyLineageResult struct {
	// The list of lineage relationship details.
	Lineages []*AnalyzeSQLLineageResponseBodyLineageResultLineages `json:"Lineages,omitempty" xml:"Lineages,omitempty" type:"Repeated"`
	// The metadata information of tables and fields.
	ObjectMetadata []*AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata `json:"ObjectMetadata,omitempty" xml:"ObjectMetadata,omitempty" type:"Repeated"`
}

func (s AnalyzeSQLLineageResponseBodyLineageResult) String() string {
	return dara.Prettify(s)
}

func (s AnalyzeSQLLineageResponseBodyLineageResult) GoString() string {
	return s.String()
}

func (s *AnalyzeSQLLineageResponseBodyLineageResult) GetLineages() []*AnalyzeSQLLineageResponseBodyLineageResultLineages {
	return s.Lineages
}

func (s *AnalyzeSQLLineageResponseBodyLineageResult) GetObjectMetadata() []*AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata {
	return s.ObjectMetadata
}

func (s *AnalyzeSQLLineageResponseBodyLineageResult) SetLineages(v []*AnalyzeSQLLineageResponseBodyLineageResultLineages) *AnalyzeSQLLineageResponseBodyLineageResult {
	s.Lineages = v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResult) SetObjectMetadata(v []*AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) *AnalyzeSQLLineageResponseBodyLineageResult {
	s.ObjectMetadata = v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResult) Validate() error {
	if s.Lineages != nil {
		for _, item := range s.Lineages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ObjectMetadata != nil {
		for _, item := range s.ObjectMetadata {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AnalyzeSQLLineageResponseBodyLineageResultLineages struct {
	// The destination.
	//
	// example:
	//
	// dmstest.a.id
	Dst *string `json:"Dst,omitempty" xml:"Dst,omitempty"`
	// The type of the lineage relationship. Valid values:
	//
	// - **FIELD_DEPEND_FIELD**: Field-to-field dependency.
	//
	// - **TABLE_DEPEND_TABLE**: Table-to-table dependency.
	//
	// - **FIELD_INFLU_TABLE**: Field-to-table impact.
	//
	// - **FIELD_INFLU_FIELD**: Field-to-field impact.
	//
	// - **TABLE_INFLU_FIELD**: Table-to-field impact.
	//
	// - **FIELD_JOIN_FIELD**: Field-to-field join.
	//
	// example:
	//
	// FIELD_DEPEND_FIELD
	LineageType *string `json:"LineageType,omitempty" xml:"LineageType,omitempty"`
	// The operation type, which indicates the location where the lineage is generated. For example, if the operation type is SELECT, it indicates that the lineage relationship originates from a SELECT statement.
	//
	// > This field is an extended field and is not currently used.
	//
	// example:
	//
	// SELECT
	OperType *string `json:"OperType,omitempty" xml:"OperType,omitempty"`
	// The processing details. This parameter is available only for field-to-field dependencies (FIELD_DEPEND_FIELD).
	ProcessDetail *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail `json:"ProcessDetail,omitempty" xml:"ProcessDetail,omitempty" type:"Struct"`
	// The source.
	//
	// example:
	//
	// dmstest.b.id
	Src *string `json:"Src,omitempty" xml:"Src,omitempty"`
}

func (s AnalyzeSQLLineageResponseBodyLineageResultLineages) String() string {
	return dara.Prettify(s)
}

func (s AnalyzeSQLLineageResponseBodyLineageResultLineages) GoString() string {
	return s.String()
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) GetDst() *string {
	return s.Dst
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) GetLineageType() *string {
	return s.LineageType
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) GetOperType() *string {
	return s.OperType
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) GetProcessDetail() *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail {
	return s.ProcessDetail
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) GetSrc() *string {
	return s.Src
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) SetDst(v string) *AnalyzeSQLLineageResponseBodyLineageResultLineages {
	s.Dst = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) SetLineageType(v string) *AnalyzeSQLLineageResponseBodyLineageResultLineages {
	s.LineageType = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) SetOperType(v string) *AnalyzeSQLLineageResponseBodyLineageResultLineages {
	s.OperType = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) SetProcessDetail(v *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) *AnalyzeSQLLineageResponseBodyLineageResultLineages {
	s.ProcessDetail = v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) SetSrc(v string) *AnalyzeSQLLineageResponseBodyLineageResultLineages {
	s.Src = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineages) Validate() error {
	if s.ProcessDetail != nil {
		if err := s.ProcessDetail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail struct {
	// The calculation method. Valid values:
	//
	// - **DIRECT**: No function or expression is used for processing.
	//
	// - **EXPR**: A function or expression is used for processing.
	//
	// example:
	//
	// DIRECT
	CalWay *string `json:"CalWay,omitempty" xml:"CalWay,omitempty"`
	// The SQL snippet for field processing.
	//
	// example:
	//
	// dmstest.b.id
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
}

func (s AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) String() string {
	return dara.Prettify(s)
}

func (s AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) GoString() string {
	return s.String()
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) GetCalWay() *string {
	return s.CalWay
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) GetCode() *string {
	return s.Code
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) SetCalWay(v string) *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail {
	s.CalWay = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) SetCode(v string) *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail {
	s.Code = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultLineagesProcessDetail) Validate() error {
	return dara.Validate(s)
}

type AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata struct {
	// The list of fields.
	Fields []*AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields `json:"Fields,omitempty" xml:"Fields,omitempty" type:"Repeated"`
	// The name of the object.
	//
	// example:
	//
	// a
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The source from which the metadata is obtained. Valid values:
	//
	// - **DDL**: The metadata definitions of databases and tables parsed from SQL statements or collected by DMS.
	//
	// - **LINEAGE**: The results parsed from lineage analysis.
	//
	// example:
	//
	// DDL
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The object type. Valid values:
	//
	// - **TABLE**: Table.
	//
	// - **VIEW**: View.
	//
	// - **TMP_TABLE**: Temporary table.
	//
	// example:
	//
	// TABLE
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) String() string {
	return dara.Prettify(s)
}

func (s AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) GoString() string {
	return s.String()
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) GetFields() []*AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields {
	return s.Fields
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) GetName() *string {
	return s.Name
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) GetSource() *string {
	return s.Source
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) GetType() *string {
	return s.Type
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) SetFields(v []*AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields) *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata {
	s.Fields = v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) SetName(v string) *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata {
	s.Name = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) SetSource(v string) *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata {
	s.Source = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) SetType(v string) *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata {
	s.Type = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadata) Validate() error {
	if s.Fields != nil {
		for _, item := range s.Fields {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields struct {
	// The name of the field.
	//
	// example:
	//
	// dmstest.a.id
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields) String() string {
	return dara.Prettify(s)
}

func (s AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields) GoString() string {
	return s.String()
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields) GetName() *string {
	return s.Name
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields) SetName(v string) *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields {
	s.Name = &v
	return s
}

func (s *AnalyzeSQLLineageResponseBodyLineageResultObjectMetadataFields) Validate() error {
	return dara.Validate(s)
}
