# gox

`gox` 是一个以 Go 泛型为核心的综合工具库，提供并发、加密、数据库类型、HTTP 客户端与服务端、字符串/切片处理、集合与数据结构、时间日期、文件 IO、图像处理、日志、错误处理、重试退避等常用功能。

- **模块路径**：`github.com/soyacen/gox`
- **Go 版本**：`go 1.27.0`
- **许可证**：MIT

## 特性

- 按功能划分的扁平包结构，包名统一使用 `x` 后缀（如 `slicex`、`stringx`、`retry`）
- 大量使用 Go 泛型，提供类型安全的切片、集合、通道操作
- 统一风格的 API：许多操作同时提供 `Func` / `FuncF` 变体或 `Must*` 变体
- 零额外抽象层，直接复用标准库类型（`time.Time`、`net/netip`、`uuid.UUID` 等）
- 完整覆盖常用基础设施场景：并发原语、可空数据库类型、HTTP 请求构建器、日志扩展等

## 安装

```bash
go get github.com/soyacen/gox@latest
```

> `databasex/mysqlx` 与 `databasex/clickhousex` 的 `UUID` 类型依赖 Go 1.27 新增的标准库 `uuid` 包，因此需要 Go 1.27+。
> `conc/gofer/*` 下的第三方协程池适配器各自是独立模块，声明为 Go 1.20。

## 包导航

### 并发与协程

| 包 | 说明 |
|---|---|
| [conc](conc) | `NoCopy` 标记类型（配合 `go vet` 的 copylocks 检查） |
| [conc/asyncbatch](conc/asyncbatch) | 异步批量处理，按批量大小或时间间隔触发批量任务 |
| [conc/atomicx](conc/atomicx) | 原子操作扩展：`IncrUint32/64`、`DecrUint32/64`、`SubUint32/64` |
| [conc/barrier](conc/barrier) | 可复用的循环屏障（类似 Java `CyclicBarrier`），支持上下文取消 |
| [conc/brave](conc/brave) | Panic 恢复执行封装：`Do`、`DoE`、`DoRE`、`Go`、`GoE`、`GoRE` |
| [conc/chanx](conc/chanx) | 泛型通道操作：`FanIn/FanOut`、`Map/Filter`、`Reduce`、`Distinct`、`Emit`、`Pipeline` 等 |
| [conc/gofer](conc/gofer) | 异步任务执行器抽象接口 `Gofer`（`Go` / `Close`） |
| [conc/gofer/ants](conc/gofer/ants) | 基于 `panjf2000/ants` 的 `Gofer` 实现（独立模块） |
| [conc/gofer/grpool](conc/gofer/grpool) | 基于 `ivpusic/grpool` 的 `Gofer` 实现（独立模块） |
| [conc/gofer/tunny](conc/gofer/tunny) | 基于 `Jeffail/tunny` 的 `Gofer` 实现（独立模块） |
| [conc/gofer/gopgpool](conc/gofer/gopgpool) | 基于 `go-playground/pool.v3` 的 `Gofer` 实现（独立模块） |
| [conc/gofer/workerpool](conc/gofer/workerpool) | 基于 `gammazero/workerpool` 的 `Gofer` 实现（独立模块） |
| [conc/goroutinex](conc/goroutinex) | 获取当前 goroutine ID（`GoID`） |
| [conc/lazyload](conc/lazyload) | 并发安全的懒加载缓存 `Group[Obj]`，支持自定义工厂与清理函数 |
| [conc/mapx](conc/mapx) | 并发安全 Map 实现：`GenericMap[K,V]`、`ShardedMap`、`ExpiredMap`、`OrderedMap`、`RWMutexMap`、`DeepCopyMap` |
| [conc/mutexx](conc/mutexx) | 互斥锁扩展：`TryLock`、`ChanMutex`、`RecursiveMutex`、`TokenRecursiveMutex`、`SpinMutex`、`GroupMutex` |
| [conc/oncex](conc/oncex) | 按 key 保证函数只执行一次的 `Group` |
| [conc/poolx](conc/poolx) | 泛型对象池 `Pool[T]`、缓冲池 `BufferPool`、分桶缓冲池 `BucketBufferPool` |
| [conc/waiter](conc/waiter) | 将 `Wait()` 转换为 channel 通知；提供 `All`、`Race`、`Retry` 并发调用辅助 |

### 网络、HTTP 与分布式

| 包 | 说明 |
|---|---|
| [addrx](addrx) | 网络地址工具：本机/公网 IP、网卡 IP、客户端 IP、IP 与整数互转、空闲端口选择 |
| [auth](auth) | Basic Auth 的编码与解码（`EncodeBasic` / `DecodeBasic`） |
| [httpx](httpx) | HTTP 工具：请求/响应/客户端上下文存取、客户端中间件链、请求转 cURL、Header 复制 |
| [httpx/mux](httpx/mux) | 基于 `http.ServeMux` 的路由器，支持路由分组、全局/分组/路由级中间件 |
| [httpx/outgoing](httpx/outgoing) | 链式 HTTP 客户端：方法、URL、Query、Header、Body、中间件与响应解析 |
| [distributed](distributed) | 分布式算法工具：确定性子集选择、Jump Consistent Hash、Van der Corput 序列 |
| [hashring](hashring) | 一致性哈希环，支持虚拟节点与节点权重 |

### 加密与安全

| 包 | 说明 |
|---|---|
| [cryptox](cryptox) | X.509 证书 PEM 字符串转换（`CertToPEMString`） |
| [cryptox/aesx](cryptox/aesx) | AES 加解密封装，支持 ECB、CBC、CFB、OFB、CTR 模式 |
| [cryptox/hmacx](cryptox/hmacx) | HMAC 签名：MD5、SHA1、SHA224/256/384/512、SHA512_224/256（字节与 Hex 双 API） |
| [cryptox/knuthx](cryptox/knuthx) | Knuth 乘法哈希 |
| [cryptox/md4x](cryptox/md4x) | MD4 哈希（`MD4` / `MD4Hex`） |
| [cryptox/md5x](cryptox/md5x) | MD5 哈希（字节/文本、原始/Hex） |
| [cryptox/rsax](cryptox/rsax) | RSA 密钥生成/加载、加密解密、SHA256 签名验签（Hex/Base64） |
| [cryptox/shax](cryptox/shax) | SHA 家族哈希：SHA1、SHA224/256/384/512、SHA512_224/256 |
| [cryptox/tlsx](cryptox/tlsx) | TLS 配置构建：服务端/客户端配置、证书池、随机自签证书 |

### 数据库

| 包 | 说明 |
|---|---|
| [databasex/clickhousex](databasex/clickhousex) | ClickHouse 可空数据类型，覆盖标量类型与 `Array[T]`、`Map[K,V]`、`TupleN`、`VariantN`、`JSON[T]`、`Dynamic[T]`、`QBit[T]` 等泛型组合类型 |
| [databasex/mysqlx](databasex/mysqlx) | 仿 `pgx/v5/pgtype` 的 MySQL 可空类型，实现 `Scanner` / `Valuer` / JSON，另含 `UUID`、`IP`、`IPPrefix`、`IPPort` |
| [databasex/pagex](databasex/pagex) | 分页参数与状态 `Page`，支持函数式 Option、Context 存取与 Protobuf 互转 |
| [databasex/sqls](databasex/sqls) | 基于正则的 SQL 注入检测（`CheckSqlInjection`） |
| [databasex/unsafesql](databasex/unsafesql) | 动态 SQL 字符串构造器，提供安全跳过与 `Must*` 变体（条件、Join、Where、OrderBy、Limit 等） |

### 字符串、转换与文本

| 包 | 说明 |
|---|---|
| [stringx](stringx) | 字符串工具：大小写/命名转换、填充、模板、HTML 转义、shell 风格分词 `ToArgv`、Builder 池、Join、匹配、裁剪等 |
| [strconvx](strconvx) | 泛型字符串解析/格式化（整数、浮点、布尔、时间、切片）、Protobuf Wrapper 解析、引号处理、零拷贝字节转换 |
| [textx](textx) | 中文、日文、韩文编码与 UTF-8 互转（GBK/GB18030/Big5/EUC-JP/EUC-KR/ShiftJIS 等） |
| [fmtx](fmtx) | `fmt.Stringer` 的反射类型常量 |

### 切片、集合与数据结构

| 包 | 说明 |
|---|---|
| [slicex](slicex) | 泛型切片工具：`Filter`、`Map`、`Reduce`、`GroupBy`、`Chunk`、`Uniq`、`Sum`、`Max/Min`、`Shuffle` 等，以及并发安全的 `RWMutexSlice` |
| [mapx](mapx) | 泛型 Map 工具：`KeySet`、`Entries`、`AppendValue`、`FromRanger`、空判断 |
| [constraintx](constraintx) | 泛型约束 `Numeric`（整数与浮点数） |
| [listx](listx) | 泛型侵入式双向链表 `List[K,V]`、队列/栈接口、无锁队列 `LockFreeQueue` |
| [ringx](ringx) | 泛型环形缓冲区，支持动态扩容/缩容 |
| [heapx](heapx) | 基于 key 的堆/优先队列，支持新增、更新、删除、查询 |
| [sortx](sortx) | 排序工具：升序/降序、冒泡/插入/选择排序、`SortFunc`/`SortStableFunc`、有序性判断 |
| [operator](operator) | 通用运算符辅助：`Pointer`、`Indirect`、`Ternary`、`TernaryFunc`、`SwitchCases` |
| [randx](randx) | 随机数与随机字符串，支持 PCG、ChaCha8 生成器池与范围随机 |
| [reflectx](reflectx) | 反射工具：字段/标签访问、非导出字段读取、间接类型/值处理、遍历 map/slice/struct |
| [protox](protox) | Protobuf 工具：消息克隆、Struct/Message 互转、Struct 合并、Wrapper 与原生切片互转、Builder |

### 时间与日期

| 包 | 说明 |
|---|---|
| [timex](timex) | 日期/小时/月/年边界计算、时间比较与零值判断、常用布局常量，以及始终按 UTC 序列化的 `UTCTime` |

### 文件、IO、运行时与系统

| 包 | 说明 |
|---|---|
| [filex](filex) | 文件/目录复制、遍历、解压、下载（到内存/文件/Reader）、按行迭代、文件大小与可读格式化 |
| [iox](iox) | IO 工具：安全 `Copy`、静默 `Close`、错误注入 Reader/Writer、长度读取 |
| [imagex](imagex) | 图像编解码（BMP/GIF/JPEG/PNG/WebP）与变换：缩放、旋转、自定义 Transformer |
| [bytex/diffx](bytex/diffx) | 基于 Patience Diff 的文本差异比较，输出 unified diff |
| [bytex/editx](bytex/editx) | 带缓冲的字节切片位置编辑：`Insert`、`Delete`、`Replace` |
| [runtimex](runtimex) | 获取调用位置 `Line` 与格式化堆栈 `Stack` |
| [osx](osx) | 系统字长查询（`WordSize`） |
| [osx/envx](osx/envx) | 带默认值与环境变量类型转换的读取函数 |
| [osx/execx](osx/execx) | 以相同参数和环境重启当前进程（`StartProcess`） |
| [osx/signalx](osx/signalx) | 同步/异步信号监听与关闭信号列表 |
| [gen](gen) | Go 代码生成辅助：`CodeWriter` 自动管理 import、包名冲突与标识符限定 |
| [tools](tools) | 构建工具占位包 |

### 日志、错误与重试

| 包 | 说明 |
|---|---|
| [slogx](slogx) | `log/slog` 扩展：格式化日志 `Infof/Errorf/...`、上下文 Attr、动态级别、多 Handler、调用栈跳过、HTTP 级别控制、类型化 Attr |
| [errorx](errorx) | 错误处理辅助：`Must`、`Ignore`、`Concern`、`Quiet`、`Join`、`UnwrapMultiErr`、`Equals`、`Break/Continue` 链式处理 |
| [backoff](backoff) | 退避算法：常量、线性、指数、斐波那契、二次、随机、抖动、上下界限制、Context 注入 |
| [retry](retry) | 链式重试策略：`MaxAttempts(n).Backoff(fn).RetryOn(cond).Exec(ctx, cmd)` 及带结果版本 |

### 上下文与数学

| 包 | 说明 |
|---|---|
| [contextx](contextx) | 截止时间收缩 `ShrinkDeadline`、上下文错误包装 `WrapContextError` |
| [mathx](mathx) | 数值比较与四舍五入：`Max`、`Min`、`Dim`、`Round` |

## 使用示例

### 切片、字符串与类型转换

```go
package main

import (
	"fmt"

	"github.com/soyacen/gox/slicex"
	"github.com/soyacen/gox/strconvx"
	"github.com/soyacen/gox/stringx"
)

func main() {
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	fmt.Println("max:", slicex.Max(nums))
	fmt.Println("uniq:", slicex.Uniq(nums))

	n, _ := strconvx.ParseInt[int]("42", 10, 0)
	fmt.Println("parsed:", n)

	fmt.Println(stringx.EnsurePrefix("gox", "https://"))
}
```

### 并发通道流

```go
ctx := context.Background()
in := chanx.Emit(ctx, 1, 2, 3, 4, 5, 6)
even := chanx.Filter(in, func(v int) bool { return v%2 == 0 })
for v := range even {
	fmt.Println(v)
}
```

### 重试与退避

```go
err := retry.MaxAttempts(5).
	Backoff(backoff.Exponential(100*time.Millisecond)).
	RetryOn(func(err error) bool { return err != nil }).
	Exec(ctx, func(ctx context.Context, attempt uint) error {
		return callRemote(ctx, attempt)
	})
```

### HTTP 客户端请求

```go
res, err := outgoing.Post().
	URL(outgoing.URLString("https://example.com/api/users")).
	Header(outgoing.SetHeader("Content-Type", "application/json")).
	Body(outgoing.JSONBody(map[string]string{"name": "gox"})).
	Send(ctx)
if err != nil {
	return err
}

fmt.Println(res.StatusCode())
text, _ := res.TextBody()
fmt.Println(text)
```

### HTTP 路由与中间件

```go
r := mux.New()

r.Use(func(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Powered-By", "gox")
		next.ServeHTTP(w, req)
	})
})

api := r.Group("/api")
api.GET("/ping", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
	w.Write([]byte("pong"))
}))

http.ListenAndServe(":8080", r)
```

### 可空数据库类型

```go
var name mysqlx.Text
var age mysqlx.Int

if err := row.Scan(&name, &age); err != nil {
	return err
}
if name.Valid {
	fmt.Println(name.String)
}
if age.Valid {
	fmt.Println(age.Int32)
}
```

### 协程池适配

各适配器只是对第三方协程池的薄封装，例如使用 `ants` 适配器：

```go
import (
	"context"

	"github.com/panjf2000/ants/v2"
	"github.com/soyacen/gox/conc/gofer"
	goferants "github.com/soyacen/gox/conc/gofer/ants"
)

pool, _ := ants.NewPool(100)
defer pool.Release()

var g gofer.Gofer = &goferants.Gofer{Pool: pool}
_ = g.Go(func() {
	// 执行异步任务
})
_ = g.Close(context.Background())
```

## 开发与测试

```bash
# 构建所有包
go build ./...

# 运行全部测试
go test -v ./...

# 或使用 Makefile
make test
```

部分 `conc/gofer/*` 适配器为独立模块，需要分别进入目录测试：

```bash
cd conc/gofer/ants && go test ./...
```

## 许可证

[MIT License](LICENSE)
