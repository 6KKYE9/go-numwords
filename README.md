# go-numwords

有时候你得把数字写成英文单词——支票金额、发票大写、或者单纯想让日志读起来不那么像机器。这个小工具把非负整数转成英文，最多支持到万亿级，连词符和 "and" 的处理按美式习惯来（`forty-five`、`one hundred twenty-three`）。

## 装

```bash
go build -o numwords ./cmd/numwords
```

## 用

每行一个数字，从标准输入喂进去：

```bash
printf "123\n1000000\n45\n" | ./numwords
# one hundred twenty-three
# one million
# forty-five
```

负数会跳过并打一条提示到 stderr，不会让整个流崩掉。

## 当库用

```go
import "numwords"

w, _ := numwords.IntToWords(1234567)
// "one million two hundred thirty-four thousand five hundred sixty-seven"
```

注意目前只支持整数，带小数点的金额得自己拆成元和分分别转。负数返回 error，没有 "negative" 前缀那套。

## License

MIT
