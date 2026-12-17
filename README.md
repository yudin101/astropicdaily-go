# astropicdaily

Bot that uploads the Astronomy Picture of the Day.

Follow astropicdaily on [Bluesky](https://bsky.app/profile/astropicdaily.bsky.social)

> [!NOTE]
> **astropicdaily is no longer active on [X (Twitter)!](https://x.com/astropicdaily)**
>
> Twitter changed their policies and now you have pay for the API.
> And I don't have money. Still active on [Bluesky](https://bsky.app/profile/astropicdaily.bsky.social), though.
> 
> This bot was rewritten from [Python](https://github.com/yudin101/astropicdaily.git) to Go.
> This Go version does not have any code to upload to Twitter.

## Run Locally

### Clone the project

```bash
git clone https://github.com/yudin101/astropicdaily-go.git
```

### Go to the project directory

```bash
cd astropicdaily-go
```

### Setup environment variables

```bash
export APOD_API_KEY=your_api_key
export BSKY_HANDLE=your_bsky_handle
export BSKY_PASSWORD=your_bsky_app_password
```

### Build and run

```bash
go build .
./astropicdaily
```

## Contributing

Contributions are always welcome!

If you’d like to contribute to this project, you can:

- **Create an Issue**: Report bugs or suggest features by [creating an issue](https://github.com/yudin101/astropicdaily-go/issues/new).
- **Open a Pull Request**: Submit code changes or improvements by [opening a pull request](https://github.com/yudin101/astropicdaily-go/pulls).

Thank you for your interest in contributing!

## License

This project is licensed under the [MIT License](https://github.com/yudin101/astropicdaily-go/blob/main/LICENSE).
