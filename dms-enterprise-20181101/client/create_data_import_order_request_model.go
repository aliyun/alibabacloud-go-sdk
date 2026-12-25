// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataImportOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAttachmentKey(v string) *CreateDataImportOrderRequest
	GetAttachmentKey() *string
	SetComment(v string) *CreateDataImportOrderRequest
	GetComment() *string
	SetParam(v *CreateDataImportOrderRequestParam) *CreateDataImportOrderRequest
	GetParam() *CreateDataImportOrderRequestParam
	SetRealLoginUserUid(v string) *CreateDataImportOrderRequest
	GetRealLoginUserUid() *string
	SetRelatedUserList(v []*int64) *CreateDataImportOrderRequest
	GetRelatedUserList() []*int64
	SetTid(v int64) *CreateDataImportOrderRequest
	GetTid() *int64
}

type CreateDataImportOrderRequest struct {
	// The attachment key of the ticket, which is used to supplement the ticket information. You can call the [GetUserUploadFileJob](https://help.aliyun.com/document_detail/206069.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// order_attachment.txt
	AttachmentKey *string `json:"AttachmentKey,omitempty" xml:"AttachmentKey,omitempty"`
	// The business background of the data import, which helps reduce communication costs.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Comment *string `json:"Comment,omitempty" xml:"Comment,omitempty"`
	// The ticket parameters.
	//
	// This parameter is required.
	Param *CreateDataImportOrderRequestParam `json:"Param,omitempty" xml:"Param,omitempty" type:"Struct"`
	// The UID of the Alibaba Cloud account that actually calls the API operation.
	//
	// example:
	//
	// 21400447956867****
	RealLoginUserUid *string `json:"RealLoginUserUid,omitempty" xml:"RealLoginUserUid,omitempty"`
	// The list of relevant users.
	RelatedUserList []*int64 `json:"RelatedUserList,omitempty" xml:"RelatedUserList,omitempty" type:"Repeated"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s CreateDataImportOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDataImportOrderRequest) GoString() string {
	return s.String()
}

func (s *CreateDataImportOrderRequest) GetAttachmentKey() *string {
	return s.AttachmentKey
}

func (s *CreateDataImportOrderRequest) GetComment() *string {
	return s.Comment
}

func (s *CreateDataImportOrderRequest) GetParam() *CreateDataImportOrderRequestParam {
	return s.Param
}

func (s *CreateDataImportOrderRequest) GetRealLoginUserUid() *string {
	return s.RealLoginUserUid
}

func (s *CreateDataImportOrderRequest) GetRelatedUserList() []*int64 {
	return s.RelatedUserList
}

func (s *CreateDataImportOrderRequest) GetTid() *int64 {
	return s.Tid
}

func (s *CreateDataImportOrderRequest) SetAttachmentKey(v string) *CreateDataImportOrderRequest {
	s.AttachmentKey = &v
	return s
}

func (s *CreateDataImportOrderRequest) SetComment(v string) *CreateDataImportOrderRequest {
	s.Comment = &v
	return s
}

func (s *CreateDataImportOrderRequest) SetParam(v *CreateDataImportOrderRequestParam) *CreateDataImportOrderRequest {
	s.Param = v
	return s
}

func (s *CreateDataImportOrderRequest) SetRealLoginUserUid(v string) *CreateDataImportOrderRequest {
	s.RealLoginUserUid = &v
	return s
}

func (s *CreateDataImportOrderRequest) SetRelatedUserList(v []*int64) *CreateDataImportOrderRequest {
	s.RelatedUserList = v
	return s
}

func (s *CreateDataImportOrderRequest) SetTid(v int64) *CreateDataImportOrderRequest {
	s.Tid = &v
	return s
}

func (s *CreateDataImportOrderRequest) Validate() error {
	if s.Param != nil {
		if err := s.Param.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDataImportOrderRequestParam struct {
	// The attachment key of the imported data. You can call the [GetUserUploadFileJob](https://help.aliyun.com/document_detail/206069.html) operation to obtain the value of this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// upload_big_file_test_orders
	AttachmentName *string `json:"AttachmentName,omitempty" xml:"AttachmentName,omitempty"`
	// The reason for the data import.
	//
	// example:
	//
	// test
	Classify *string `json:"Classify,omitempty" xml:"Classify,omitempty"`
	// Specifies whether the first row of the CSV file contains column names. Valid values:
	//
	// - **true**: The first row of the CSV file contains column names.
	//
	// - **false**: The first row of the CSV file contains data.
	//
	// > If **FileType*	- is set to **CSV**, this parameter is required.
	//
	// example:
	//
	// true
	CsvFirstRowIsColumnDef *bool `json:"CsvFirstRowIsColumnDef,omitempty" xml:"CsvFirstRowIsColumnDef,omitempty"`
	// The list of databases to which data is to be imported. Currently, you can import data to only one database at a time.
	//
	// This parameter is required.
	DbItemList []*CreateDataImportOrderRequestParamDbItemList `json:"DbItemList,omitempty" xml:"DbItemList,omitempty" type:"Repeated"`
	// The execution method of the ticket. Valid values:
	//
	// - **COMMITOR**: The submitter executes the ticket after the ticket is approved.
	//
	// - **AUTO**: The ticket is automatically executed after it is approved.
	//
	// - **LAST_AUDITOR**: The last approver executes the ticket after the ticket is approved.
	//
	// example:
	//
	// COMMITOR
	ExecMode *string `json:"ExecMode,omitempty" xml:"ExecMode,omitempty"`
	// The encoding format of the file. Valid values:
	//
	// - **AUTO**: Automatic recognition.
	//
	// - **UTF-8**: UTF-8 encoding.
	//
	// - **GBK**: GBK encoding.
	//
	// - **ISO-8859-1**: ISO-8859-1 encoding.
	//
	// example:
	//
	// AUTO
	FileEncoding *string `json:"FileEncoding,omitempty" xml:"FileEncoding,omitempty"`
	// The type of the file. Valid values:
	//
	// - **SQL**: SQL file.
	//
	// - **CSV**: CSV file.
	//
	// - **EXCEL**: Excel file.
	//
	// - **JSON**: JSON file. Only specific databases, such as MongoDB, support JSON files.
	//
	// This parameter is required.
	//
	// example:
	//
	// CSV
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// Specifies whether to ignore errors. Valid values:
	//
	// - **true**: Ignores errors. If an error occurs, the failed SQL script is skipped and the execution continues.
	//
	// - **false**: Does not ignore errors. If an error occurs, the subsequent SQL scripts are interrupted and no longer executed.
	//
	// example:
	//
	// false
	IgnoreError *bool `json:"IgnoreError,omitempty" xml:"IgnoreError,omitempty"`
	// The import mode. Valid values:
	//
	// - **FAST_MODE**: Fast mode. The file is read during the execution phase, and the SQL statements are directly executed in the specified destination database. This mode has lower security than the safe mode but higher execution efficiency.
	//
	// - **SAFE_MODE**: Safe mode. The file is parsed during the precheck phase, and the SQL or CSV data is cached in the database. During the execution phase, the data is read from the cache and executed in the specified destination database. This mode has higher security but lower execution efficiency than the fast mode.
	//
	// example:
	//
	// FAST_MODE
	ImportMode *string `json:"ImportMode,omitempty" xml:"ImportMode,omitempty"`
	// The insert type. Valid values:
	//
	// - **INSERT**: The database checks the primary key when data is inserted. If a duplicate primary key exists, an error is reported.
	//
	// - **INSERT_IGNORE**: If an identical record already exists in the table, the new data is ignored.
	//
	// - **REPLACE_INTO**: If a row of data already exists in the table based on the primary key or unique index, the existing row is deleted before the new data is inserted.
	//
	// > If **FileType*	- is set to **CSV**, this parameter is required.
	//
	// example:
	//
	// INSERT
	InsertType *string `json:"InsertType,omitempty" xml:"InsertType,omitempty"`
	// The attachment key of the rollback SQL statement. You can call the [GetUserUploadFileJob](https://help.aliyun.com/document_detail/206069.html) operation to obtain the value of this parameter.
	//
	// > If **RollbackSqlType*	- is set to **ATTACHMENT**, this parameter is required.
	//
	// example:
	//
	// rollback.sql
	RollbackAttachmentName *string `json:"RollbackAttachmentName,omitempty" xml:"RollbackAttachmentName,omitempty"`
	// The rollback SQL statement.
	//
	// > If **RollbackSqlType*	- is set to **TEXT**, this parameter is required.
	//
	// example:
	//
	// empty
	RollbackSQL *string `json:"RollbackSQL,omitempty" xml:"RollbackSQL,omitempty"`
	// The submission method of the rollback SQL statement. Valid values:
	//
	// - **TEXT**: Text.
	//
	// - **ATTACHMENT**: Attachment.
	//
	// example:
	//
	// TEXT
	RollbackSqlType *string `json:"RollbackSqlType,omitempty" xml:"RollbackSqlType,omitempty"`
	// The name of the destination table to which data in the CSV file is imported.
	//
	// > If **FileType*	- is set to **CSV**, this parameter is required.
	//
	// example:
	//
	// Table_text
	TableName *string `json:"TableName,omitempty" xml:"TableName,omitempty"`
}

func (s CreateDataImportOrderRequestParam) String() string {
	return dara.Prettify(s)
}

func (s CreateDataImportOrderRequestParam) GoString() string {
	return s.String()
}

func (s *CreateDataImportOrderRequestParam) GetAttachmentName() *string {
	return s.AttachmentName
}

func (s *CreateDataImportOrderRequestParam) GetClassify() *string {
	return s.Classify
}

func (s *CreateDataImportOrderRequestParam) GetCsvFirstRowIsColumnDef() *bool {
	return s.CsvFirstRowIsColumnDef
}

func (s *CreateDataImportOrderRequestParam) GetDbItemList() []*CreateDataImportOrderRequestParamDbItemList {
	return s.DbItemList
}

func (s *CreateDataImportOrderRequestParam) GetExecMode() *string {
	return s.ExecMode
}

func (s *CreateDataImportOrderRequestParam) GetFileEncoding() *string {
	return s.FileEncoding
}

func (s *CreateDataImportOrderRequestParam) GetFileType() *string {
	return s.FileType
}

func (s *CreateDataImportOrderRequestParam) GetIgnoreError() *bool {
	return s.IgnoreError
}

func (s *CreateDataImportOrderRequestParam) GetImportMode() *string {
	return s.ImportMode
}

func (s *CreateDataImportOrderRequestParam) GetInsertType() *string {
	return s.InsertType
}

func (s *CreateDataImportOrderRequestParam) GetRollbackAttachmentName() *string {
	return s.RollbackAttachmentName
}

func (s *CreateDataImportOrderRequestParam) GetRollbackSQL() *string {
	return s.RollbackSQL
}

func (s *CreateDataImportOrderRequestParam) GetRollbackSqlType() *string {
	return s.RollbackSqlType
}

func (s *CreateDataImportOrderRequestParam) GetTableName() *string {
	return s.TableName
}

func (s *CreateDataImportOrderRequestParam) SetAttachmentName(v string) *CreateDataImportOrderRequestParam {
	s.AttachmentName = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetClassify(v string) *CreateDataImportOrderRequestParam {
	s.Classify = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetCsvFirstRowIsColumnDef(v bool) *CreateDataImportOrderRequestParam {
	s.CsvFirstRowIsColumnDef = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetDbItemList(v []*CreateDataImportOrderRequestParamDbItemList) *CreateDataImportOrderRequestParam {
	s.DbItemList = v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetExecMode(v string) *CreateDataImportOrderRequestParam {
	s.ExecMode = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetFileEncoding(v string) *CreateDataImportOrderRequestParam {
	s.FileEncoding = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetFileType(v string) *CreateDataImportOrderRequestParam {
	s.FileType = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetIgnoreError(v bool) *CreateDataImportOrderRequestParam {
	s.IgnoreError = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetImportMode(v string) *CreateDataImportOrderRequestParam {
	s.ImportMode = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetInsertType(v string) *CreateDataImportOrderRequestParam {
	s.InsertType = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetRollbackAttachmentName(v string) *CreateDataImportOrderRequestParam {
	s.RollbackAttachmentName = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetRollbackSQL(v string) *CreateDataImportOrderRequestParam {
	s.RollbackSQL = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetRollbackSqlType(v string) *CreateDataImportOrderRequestParam {
	s.RollbackSqlType = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) SetTableName(v string) *CreateDataImportOrderRequestParam {
	s.TableName = &v
	return s
}

func (s *CreateDataImportOrderRequestParam) Validate() error {
	if s.DbItemList != nil {
		for _, item := range s.DbItemList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDataImportOrderRequestParamDbItemList struct {
	// The ID of the database. Databases are classified into physical databases and logical databases:
	//
	// - Physical database ID: You can call the [ListDatabases](https://help.aliyun.com/document_detail/141873.html) or [SearchDatabase](https://help.aliyun.com/document_detail/141876.html) operation to obtain the value of this parameter.
	//
	// - Logical database ID: You can call the [ListLogicDatabases](https://help.aliyun.com/document_detail/141874.html) or [SearchDatabase](https://help.aliyun.com/document_detail/141876.html) operation to obtain the value of this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1860****
	DbId *int64 `json:"DbId,omitempty" xml:"DbId,omitempty"`
	// Specifies whether the database is a logical database. Valid values:
	//
	// - **true**: The database is a logical database.
	//
	// - **false**: The database is a physical database.
	//
	// > If you set this parameter to **true**, the destination database must be a logical database.
	//
	// This parameter is required.
	//
	// example:
	//
	// false
	Logic *bool `json:"Logic,omitempty" xml:"Logic,omitempty"`
}

func (s CreateDataImportOrderRequestParamDbItemList) String() string {
	return dara.Prettify(s)
}

func (s CreateDataImportOrderRequestParamDbItemList) GoString() string {
	return s.String()
}

func (s *CreateDataImportOrderRequestParamDbItemList) GetDbId() *int64 {
	return s.DbId
}

func (s *CreateDataImportOrderRequestParamDbItemList) GetLogic() *bool {
	return s.Logic
}

func (s *CreateDataImportOrderRequestParamDbItemList) SetDbId(v int64) *CreateDataImportOrderRequestParamDbItemList {
	s.DbId = &v
	return s
}

func (s *CreateDataImportOrderRequestParamDbItemList) SetLogic(v bool) *CreateDataImportOrderRequestParamDbItemList {
	s.Logic = &v
	return s
}

func (s *CreateDataImportOrderRequestParamDbItemList) Validate() error {
	return dara.Validate(s)
}
