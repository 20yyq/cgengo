<!--
 * @Author       : Eacher
 * @Date         : 2026-05-25 08:13:11
 * @LastEditTime : 2026-08-29 09:20:52
 * @LastEditors  : Eacher
 * --------------------------------------------------------------------------------<
 * @Description  : Please edit a descrition about this file at here.
 * --------------------------------------------------------------------------------<
-->
# cgengo
A tool that converts sampling data from a C language header file to a Go language API.

### Installation

```bash
$ go install github.com/20yyq/cgengo@latest
```

### Using

#### Config
```yaml
GENERATOR:
  # 当前命令行目录下生成子目录 cublas 并生成type.go  const.go func.go 三个解析生成的go代码
  PackageName: cublas
  # TODO
  PackageDescription: "Package NVIDIA cublas bindings"
  PackageLicense: |-
      // 开源协议
  CgoFlags: ["单行Cgo标志","单行Cgo标志","单行Cgo标志","#cgo CFLAGS: -I/usr/local/cuda/include"]
  # true 写入文件 false 打印生成的所有go代码
  Println: false 
PARSER:
  # 系统头文件
  SysIncludePaths: ["/usr/include","/usr/local/cuda/include","/usr/lib/gcc/x86_64-linux-gnu/12/include"]
  # 项目头文件
  IncludePaths: ["/usr/local/cuda/include"]
  # TODO 导入目录下所有头文件（未来）
  SourcesPaths: ["./"]
  # 所有需要解析的头文件列表
  SourcesFiles: ["/usr/local/cuda/include/nvml.h"]
  # 生成的go代码func名的前缀  默认为 _
  FuncNamePrefix: "Capi_"
```


```bash
$ ./cgengo parser --cfg=/usr/local/xxxx.yaml
```