# Download

Download links inside `tracker.yaml` with resume capability when download stopped.
It utilize HTTP Range header. Refure to download if server doesn't support it.

Prepare your `tracker.yaml`
```yaml
- link: https://someurl.to/download/1
- link: https://someurl.to/download/2
```

With file already in place, hit `./download`

If link changed, simply replace the `link` part inside your `tracker.yaml`.