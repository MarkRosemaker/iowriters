`iowriters` is a collection of small Go packages that each hold one reusable
[`io.Writer`](https://pkg.go.dev/io#Writer), for programs that copy, download or compress data and want to do one more
thing with it on the way.

Because each is an ordinary `io.Writer`, it fits into the code you have: put it next to your file with `io.MultiWriter`,
and `io.Copy` does the rest. They use nothing but the standard library.
