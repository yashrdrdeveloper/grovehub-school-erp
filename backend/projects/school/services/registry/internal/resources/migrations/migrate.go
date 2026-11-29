package migrations

import (
 "context"
 "database/sql"
 _ "embed"
 "errors"
)

//go:embed 001_schools.sql
var schema string

//go:embed 002_school_rename.sql
var renameSchema string

//go:embed 003_school_version.sql
var versionSchema string

//go:embed 004_rename_delivery.sql
var deliverySchema string

//go:embed 005_school_status.sql
var statusSchema string

//go:embed 006_status_delivery.sql
var statusDeliverySchema string

//go:embed 007_session_generation.sql
var sessionGenerationSchema string

//go:embed 008_remove_session_generation.sql
var removeSessionGenerationSchema string

const Version=8

func Apply(ctx context.Context,db *sql.DB)error{
 tx,err:=db.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(80228110)");err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"CREATE SCHEMA IF NOT EXISTS school_registry; CREATE TABLE IF NOT EXISTS school_registry.schema_version(version integer PRIMARY KEY)");err!=nil{return err}
 var version int
 if err=tx.QueryRowContext(ctx,"SELECT COALESCE(MAX(version),0) FROM school_registry.schema_version").Scan(&version);err!=nil{return err}
 if version>Version{return errors.New("school registry schema is newer than binary")}
 if version==0{
  if _,err=tx.ExecContext(ctx,schema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(1)");err!=nil{return err}
 }
 if version<2{
  if _,err=tx.ExecContext(ctx,renameSchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(2)");err!=nil{return err}
 }
 if version<3{
  if _,err=tx.ExecContext(ctx,versionSchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(3)");err!=nil{return err}
 }
 if version<4{
  if _,err=tx.ExecContext(ctx,deliverySchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(4)");err!=nil{return err}
 }
 if version<5{
  if _,err=tx.ExecContext(ctx,statusSchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(5)");err!=nil{return err}
 }
 if version<6{
  if _,err=tx.ExecContext(ctx,statusDeliverySchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(6)");err!=nil{return err}
 }
 if version<7{
  if _,err=tx.ExecContext(ctx,sessionGenerationSchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(7)");err!=nil{return err}
 }
 if version<8{
  if _,err=tx.ExecContext(ctx,removeSessionGenerationSchema);err!=nil{return err}
  if _,err=tx.ExecContext(ctx,"INSERT INTO school_registry.schema_version(version) VALUES(8)");err!=nil{return err}
 }
 return tx.Commit()
}
func Check(ctx context.Context,db *sql.DB)error{
 var version int
 if err:=db.QueryRowContext(ctx,"SELECT COALESCE(MAX(version),0) FROM school_registry.schema_version").Scan(&version);err!=nil||version!=Version{return errors.New("school registry migration required")}
 return nil
}
