# IET-Devscape-bootcamp
 
Go CLI Blackjack:
Hey! This is a simple command-line Blackjack (21) game I wrote in Go. I wanted to build something fun for the terminal, so welcome to the Satta Bazaar Las Vegas.

How to run it:
As long as you have Go installed on your computer, you can just download the code, open your terminal in that folder, and run:

>>> go run main.go

How to play:
You're playing against the computer (the dealer). The goal is to get your hand's score as close to 21 as possible without going over.
When you run the game, you'll see your cards and one of the dealer's cards.

Type d and press Enter to draw another card (Hit).
Type s and press Enter to keep your hand and pass the turn (Stand).

A few things the game handles automatically:
It uses a proper 52-card deck that gets shuffled randomly every time.
Face cards (J, Q, K) are worth 10.
Aces automatically count as 11, but if drawing a card would make you bust, the Ace drops to a 1.

The dealer plays by standard casino rules and will keep drawing until their score is at least 17.

Have fun and try not to bust!
