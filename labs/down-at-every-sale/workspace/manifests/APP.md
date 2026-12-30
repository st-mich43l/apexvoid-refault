# What the shop answers on port 8080

| Address | Answer |
| --- | --- |
| `/` | The front page |
| `/records/<n>` | One record, with the number left, which the shop asks the warehouse for |
| `/health` | 200 when the shop can also reach the warehouse |
| `/ping` | 200 from the shop itself |

A rare bug can leave a copy hanging: it stays running and answers nothing, until it is restarted.
