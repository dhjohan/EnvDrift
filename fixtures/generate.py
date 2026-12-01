import os

HERE = os.path.dirname(os.path.abspath(__file__))
CASES = os.path.join(HERE, "cases")

TEXT_CASES = {
    "01-empty.env": "",
    "02-comment-only.env": "# just a comment\n# another\n",
    "03-bare-key.env": "KEY\n",
    "04-empty-value.env": "KEY=\n",
    "05-duplicate-keys.env": "A=1\nA=2\n",
    "06-basic.env": "FOO=bar\nBAZ=qux\n",
    "07-spaces-around-eq.env": "KEY = value\n",
    "08-eq-in-value.env": "KEY=va=lue\n",
    "09-empty-key.env": "=value\n",
    "10-inline-comment-unquoted.env": "KEY=value # comment\n",
    "11-inline-comment-double.env": 'KEY="value" # comment\n',
    "12-inline-comment-single.env": "KEY='value' # comment\n",
    "13-double-quotes.env": 'KEY="double quoted"\n',
    "14-single-quotes.env": "KEY='single quoted'\n",
    "15-backtick.env": "KEY=`backtick`\n",
    "16-unterminated-quote.env": 'KEY="unterminated\n',
    "17-escaped-quote-double.env": 'KEY="say \\"hi\\""\n',
    "18-multiline-double.env": 'KEY="line1\nline2"\n',
    "19-multiline-unterminated.env": 'KEY="line1\nline2\n',
    "20-interp-dollar.env": "A=$VAR\nB=${VAR}\nC=$UNDEFINED_VAR\n",
    "21-interp-default.env": "A=${VAR:-default}\nB=${UNDEFINED:-def}\nC=${EMPTY:-def}\n",
    "22-interp-escape.env": "A=$$\nB=\\$VAR\nC=$${VAR}\n",
    "23-export-prefix.env": "export KEY=value\n",
    "24-yaml-separator.env": "KEY: value\n",
    "25-trailing-space-value.env": "KEY=value   \n",
    "26-leading-space-value.env": "KEY= value\n",
    "27-tab-in-key.env": "KE\tY=value\n",
    "28-space-in-key.env": "KEY NAME=value\n",
    "29-key-chars.env": "A.B-C_D=x\n",
    "30-unicode-value.env": "KEY=héllo 🌍\n",
    "31-quoted-key.env": '"KEY"=value\n',
    "32-single-quote-escape.env": "KEY='it\\'s'\n",
    "33-hash-in-value.env": "KEY=val#ue\n",
    "34-comment-line.env": "#KEY=value\n",
    "35-value-only-spaces.env": "KEY=   \n",
    "36-interp-nested.env": "A=${VAR:-${OTHER}}\n",
    "37-dollar-brace-unclosed.env": "A=${VAR\n",
    "38-backslash-n.env": "A=line1\\nline2\n",
    "40-spaces-empty-key.env": "   =x\n",
    "41-mixed-crlf-lf.env": "A=1\r\nB=2\n",
}

BYTES_CASES = {
    "42-bom.env": b"\xef\xbb\xbfKEY=value\n",
    "43-crlf.env": b"KEY=value\r\nOTHER=x\r\n",
    "44-cr.env": b"KEY=value\rOTHER=x",
    "45-u2028.env": "KEY=value\u2028NEXT=1".encode("utf-8"),
    "46-nbsp-key.env": "KEY\u00a0=nbsp\n".encode("utf-8"),
    "47-invalid-utf8.env": b"KEY=va\xfflue\n",
    "48-nul-byte.env": b"KEY=va\x00lue\n",
    "49-long-line-70k.env": b"KEY=" + b"x" * 70000 + b"\n",
    "50-many-keys.env": "".join("K%03d=v%d\n" % (i, i) for i in range(500)).encode("utf-8"),
    "51-crlf-empty.env": b"\r\n",
}


def main() -> int:
    os.makedirs(CASES, exist_ok=True)
    for name in os.listdir(CASES):
        if name.endswith(".env"):
            os.remove(os.path.join(CASES, name))
    count = 0
    for name, text in sorted(TEXT_CASES.items()):
        with open(os.path.join(CASES, name), "wb") as fh:
            fh.write(text.encode("utf-8"))
        count += 1
    for name, data in sorted(BYTES_CASES.items()):
        with open(os.path.join(CASES, name), "wb") as fh:
            fh.write(data)
        count += 1
    print("wrote %d fixtures to %s" % (count, CASES))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
