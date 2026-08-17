# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

机舱操作权限的排队会丢人，请帮我修复。

同一个电池舱只允许一个人持有操作权限，后到的排队等待。现在只要队伍里有人中途放弃（客户端取消请求或 30 秒超时退出），排在他前面的人也一起从队列里消失了：

- op-holder 持有权限，op-first 先排队，op-second 后排队，此时 GET /api/cabins/{id} 的 queue_len=2；
- op-second 取消自己的请求后，queue_len 直接变成 0，可 op-first 明明还在等；
- op-holder 释放权限后没有任何人被升位，holder 变成空，op-first 的请求一直挂到 30 秒超时返回 408。

只有一个人排队时取消看不出问题。现场表现就是巡检员排了半天队，前面的人一走，自己的申请反而永远批不下来，只能重新申请。

期望：某个等待者放弃时只把他自己从队列里摘掉，其余等待者保持原有先后顺序，权限释放后按先到先得升位。修复后请保证 go test ./... 全绿，不要修改或跳过测试。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t010-01
- 仓库地址：https://github.com/11DingKing/go-eb409f-t010-01.git
- parent SHA：be7c211548cba36d6d721e77b3e26a271aac371a

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t010-01.git bug-repro
cd bug-repro
git checkout --detach be7c211548cba36d6d721e77b3e26a271aac371a
go test ./... -run "^TestCancelledWaiterKeepsEarlierWaitersQueued$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestCancelledWaiterKeepsEarlierWaitersQueued$" -count=1 -v
?   	github.com/ejina/esd/cmd/server	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/app	0.037s [no tests to run]
?   	github.com/ejina/esd/internal/config	[no test files]
=== RUN   TestCancelledWaiterKeepsEarlierWaitersQueued
    cabin_queue_test.go:53: queue length after one waiter gave up = 0, want 1 (op-first must stay queued)
--- FAIL: TestCancelledWaiterKeepsEarlierWaitersQueued (0.01s)
FAIL
FAIL	github.com/ejina/esd/internal/domain	0.044s
?   	github.com/ejina/esd/internal/httpapi	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/notify	0.034s [no tests to run]
?   	github.com/ejina/esd/internal/store	[no test files]
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestCancelledWaiterKeepsEarlierWaitersQueued$" -count=1 -v
?   	github.com/ejina/esd/cmd/server	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/app	0.002s [no tests to run]
?   	github.com/ejina/esd/internal/config	[no test files]
=== RUN   TestCancelledWaiterKeepsEarlierWaitersQueued
    cabin_queue_test.go:53: queue length after one waiter gave up = 0, want 1 (op-first must stay queued)
--- FAIL: TestCancelledWaiterKeepsEarlierWaitersQueued (0.01s)
FAIL
FAIL	github.com/ejina/esd/internal/domain	0.008s
?   	github.com/ejina/esd/internal/httpapi	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/notify	0.001s [no tests to run]
?   	github.com/ejina/esd/internal/store	[no test files]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

定向测试通过：go test ./... -run '^TestCancelledWaiterKeepsEarlierWaitersQueued$' -count=1 -v
全量回归 go test -timeout=120s -count=1 ./... 通过，go build ./... 与 go vet ./... 通过
中间等待者放弃后队列长度由 2 变为 1、先排队者仍在队列并在释放后被升位为 holder；只有单个等待者时取消后队列清空的既有行为保持不变；不得修改或跳过既有测试
