# kagome-bot

kagome-bot is a slack bot which tokenizes a sentence and uploads it's lattice image.

![slack_-_kuromoji](https://user-images.githubusercontent.com/4232165/32312309-8e57949c-bfe0-11e7-9664-54015c9e3be4.png)


:warning: To draw a lattice, kagome-bot uses graphviz . You need graphviz installed.


# Usage

```
$ go install github.com/ikawaha/kagome-bot
$ kagome-bot <app-level-token> <bot-token>
# or pass tokens via environment variables (recommended to avoid exposing tokens in process listings)
$ SLACK_APP_TOKEN=<app-level-token> SLACK_BOT_TOKEN=<bot-token> kagome-bot
```

When positional arguments are provided, they take precedence over `SLACK_APP_TOKEN` and `SLACK_BOT_TOKEN`.

To enable debug logging, set `KAGOME_BOT_DEBUG` to `true` or `1`. Debug logging is off by default.

```
$ KAGOME_BOT_DEBUG=true kagome-bot <app-level-token> <bot-token>
```

Note that debug logs contain the messages the bot receives, so take care where you store or share them.

The required tokens and permissions are:

* app-level token (enable socket mode)
    * subscribe to bot events
        * message.channels
        * message.im - If you want to use in DM
* bot token
    * channels:history
    * channels:join
    * chat:write
    * files:write
    * users:read    

## slash command

The slash command supports multiple dictionaries, e.g. `/tokenize-uni`, `/tokenize-neologd`.
The bot switches dictionaries from suffix string.
The bot supports the following suffix strings.

* `uni` - [github.com/ikawaha/kagome-dict/uni](https://github.com/ikawaha/kagome-dict/uni)
* `neologd` - [github.com/ikawaha/kagome-dict-ipa-neologd](https://github.com/ikawaha/kagome-dict-ipa-neologd)
* `ipa` (default) - [github.com/ikawaha/kagome-dict/tree/master/ipa](https://github.com/ikawaha/kagome-dict/tree/master/ipa) 

## load dictionaries on startup

Loading dictionaries on init() in [client/tokenizer.go](client/tokenizer.go).

# License

MIT
