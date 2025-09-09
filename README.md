# barQRista
barQRista is an experimental barcode and QR reader using [fyne](https://github.com/fyne-io/fyne) and OpenCV

## Usage
barQRista does not have any command line arguments

```
barqrista
```

`barqrista` will connect to a video capture device and print the decoded string to the console

`cmd-q` to quit.

## Building
Install OpenCV using your favorite package manager for your operating system

Then, simply run the following, which will dump the binary [here](./bin)

```
make build-local
```
