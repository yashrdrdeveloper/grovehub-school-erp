package main

import (
 "fmt"
 "log"
 "os"
 "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/operatoradmin"
 "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/provisioningadmin"
 "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/launcher"
)

func main() {
 if len(os.Args)>1{
  if os.Args[1]=="prepare-tenant" || os.Args[1]=="register-tenant" || os.Args[1]=="verify-tenant" {
   if err:=provisioningadmin.Run(os.Args[1:],os.Stdout);err!=nil{log.Fatal(err)}
   return
  }
  if err:=operatoradmin.Run(os.Args[1:],os.Stdin);err!=nil{log.Fatal(err)}
  fmt.Println("Operator administration command completed")
  return
 }
 if err:=launcher.Run();err!=nil{log.Fatal(err)}
}
