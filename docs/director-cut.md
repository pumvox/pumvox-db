# The Director's cut and $VOX

## Two plans

| Plan | Who | What a film holds |
|---|---|---|
| **Open** | everyone | the last 24 hours of any coin, up to 6,000 trades. For most pump.fun coins that is their whole life |
| **Director's cut** | wallets holding **250,000 $VOX** | every film back to the coin's first trade, opening scene included, up to 30,000 trades |

The server enforces the plan on every reel call. A deployment with no contract set serves every reel as the
Director's cut and marks it `preview: true`.

## How a wallet is checked

Nothing is stored. A visitor signs one message, the key carries it, and every reel call checks it again.

1. **Sign in once.** The wallet signs this message, the Sign In With Solana lines the browser writes and the server
   checks word for word:

   ```
   pumvox.fun wants you to sign in with your Solana account:
   <wallet>

   Sign in to Pumvox with this wallet to take your seat and check its Director's cut. This signs no transaction and moves no funds.

   URI: https://pumvox.fun
   Version: 1
   Chain ID: mainnet
   Issued At: <time>
   Expiration Time: <time>
   ```

2. **The key.** The message and its signature are packed into a key: `vx_` followed by URL-safe base64 of
   `{"m": message, "s": signature}`. A key made for a browser lasts 12 hours. **Your seat** also makes a key for an
   agent or a script, valid for 30 days.
3. **Each call.** The key travels as `Authorization: Bearer vx_...`. The server checks the ed25519 signature against
   the wallet, that the message names this site, that it is inside its dates, and the wallet's $VOX on chain: every token
   account it holds for the mint, either token program, cached for a minute.

A wrong or expired key is an error (`401 BAD_KEY`), never a silent downgrade. No key is the Open plan.

## With the SDKs

```bash
export PUMVOX_KEY=vx_...      # from Your seat, "Make a 30 day key for an agent"
pumvox license                # your plan, your wallet and what it holds
pumvox film <mint>            # now the whole film
```

## The contract

The $VOX contract goes up on the Pumvox X account first, pinned, and the site prints the same address in the footer of
every page. Any other address with the same ticker is not ours.
