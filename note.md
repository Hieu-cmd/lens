# Note

## Config file format

- Sửa config file: Sửa thành file .toml

```toml
[storage]
selected = "s3"

[capture]
# Directory to save files (default: $XDG_PICTURES_DIR || ~/Pictures), get from environment variable or use default value
directory = "" # can not be empty, if empty, throw error, when init config file, auto set value from environment variable or default value
# Filename pattern with tokens: %y=year, %mo=month, %d=day, %h=hour, %mi=minute, %s=second
pattern = "Lens/%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s"
# Default image format: png (default) or jpeg
format = "png"
# Show cursor in image after capture - wayland does not show cursor (true/false default: false)
show_cursor = false

[clipboard]
# default support: wl-copy
command = "wl-copy"

[notification]
# default support: notify-send
command = "notify-send"

[provider]
# AWS S3
[provider.s3]
region = ""
bucket = ""
access_key_id = ""
secret_access_key = ""
# Optional: custom public URL base
## if empty or not set, it will be auto-generated - URL will be like: https://<bucket>.s3.<region>.amazonaws.com/<key>
## key is the same as [capture.pattern]
# public_url_base = ""
```

- Default flags in `lens screenshot` command: `-t all --copy-binary`

| Flag             | Description                                                                          |
| ---------------- | ------------------------------------------------------------------------------------ |
| `-t`, `target`   | Capture (`area` \| `window` \| `screen` \| `all`), default is `all`                  |
| `-e, --annotate` | Open annotation tool (satty) after capture                                           |
| `-f, --format`   | Image format: `png`, `jpeg` (default: `png`)                                         |
| `-u, --upload`   | Upload screenshot to configured storage [storage.selected]                           |
| `--no-save`      | Do not save screenshot to file                                                       |
| `--copy-binary`  | Copy binary data of screenshot to clipboard                                          |
| `--copy-path`    | Copy path of screenshot to clipboard                                                 |
| `--copy-url`     | Copy uploaded url of screenshot to clipboard (Must contain -u flag or --upload flag) |
| `--open-file`    | Open file after capture `xdg-open <file-path>`                                       |
| `--open-folder`  | Open folder containing the file in file manager `xdg-open <folder-path>`             |
| `--show-cursor`  | Show cursor in image after capture                                                   |
| `--delete`       | Delete file (you can delete file after upload or save)                               |

## Features

- Notice order of flags: `--copy-binary`, `--copy-path`, `--copy-url`, it will be written to clipboard in order you set the flags

  ```bash
  lens ss -t area -u --copy-binary --copy-path --copy-url --format jpeg
  ```

  It will copy the binary data of screenshot to clipboard, then copy the path of screenshot to clipboard, then copy the uploaded url of screenshot to clipboard, so the last clipboard will be the uploaded url of screenshot.

- Use `swappy` instead of `satty` to annotate the screenshot
- Về chụp monitor và window, hiện tại chỉ support `hyprland`, nên hãy code sao để có thể mở rộng cho các compositor khác
- Trong `internal/infrastructure`, hãy gom thành các folder cho các kiểu adapter khác nhau, chứ không dàn hết ra như hiện tại

## Đánh giá sau plan lens-screenshot-v2

1. Race Condition với Clipboard: Khi thực hiện sequential copy (ví dụ: copy path rồi copy URL), một số Clipboard Manager trên Linux có thể gặp race condition nếu các lệnh wl-copy gọi quá sát nhau. Bạn có thể cân nhắc thêm một delay cực nhỏ (vài ms) giữa các lệnh copy nếu gặp vấn đề này.
