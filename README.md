# Snong - Snake + Pong

A unique CLI game that combines the mechanics of Snake and Pong! Two players control snake-like paddles to bounce a ball at each other. Watch out - if you hit your own paddle's tail, you lose the round!

## Game Rules

- Two players control paddles that move in blocks like Snake
- Bounce the ball back and forth between paddles
- **Self-Collision Rule**: If a player's paddle head hits its own tail, that player loses the round and the opponent scores a point
- Each time you score, your paddle grows by one block (just like in Snake!)
- The ball gets slightly faster with each paddle hit
- If the ball goes past your paddle, the opponent scores

## Controls

- **Player 1 (Green)**: WASD keys
  - W: Move up
  - S: Move down
  - A: Move left
  - D: Move right

- **Player 2 (Blue)**: Arrow keys
  - ↑: Move up
  - ↓: Move down
  - ←: Move left
  - →: Move right

- **Game Controls**:
  - SPACE or P: Pause/Unpause
  - Q or ESC: Quit game

## Installation

### Prerequisites
- Go 1.16 or higher

### Building from source

```bash
# Clone the repository
git clone https://github.com/isaacr04/snake-pong.git
cd snake-pong

# Install dependencies
go mod download

# Build the game
go build -o snong

# Run the game
./snong
```

Or simply run directly:
```bash
go run main.go
```

## How to Play

1. Run the game executable
2. Read the welcome screen for instructions
3. Press any key to start
4. Player 1 uses WASD, Player 2 uses arrow keys
5. Move your snake-like paddle to hit the ball
6. Avoid hitting your own tail!
7. First to reach your target score wins (or play until you want to quit)

## Strategy Tips

- **Length Management**: As your paddle grows longer, you need more space to maneuver safely
- **Positioning**: Try to position your paddle head where the ball will be, not where it is
- **Space Awareness**: Keep track of where your tail is - self-collision is instant death!
- **Defensive Play**: Sometimes it's better to give up a point than risk hitting yourself
- **Offensive Play**: Make the ball bounce at angles that are hard for your opponent to reach

## Features

- Real-time two-player gameplay
- Snake-like paddle movement with growing length
- Self-collision detection
- Dynamic ball physics with speed increase
- Score tracking
- Pause functionality
- Colorful terminal UI
- Cross-platform support (Linux, macOS, Windows)

## Technical Details

Built with:
- Go programming language
- [tcell](https://github.com/gdamore/tcell) - Terminal handling library

## License

See LICENSE file for details.

## Contributing

Feel free to open issues or submit pull requests!

## Credits

Created as a unique twist on classic arcade games, combining Snake and Pong mechanics for a challenging two-player experience.

Enjoy the game!
