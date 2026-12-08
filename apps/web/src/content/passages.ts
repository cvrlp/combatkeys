export interface Passage {
  id: string;
  body: string;
  source: string;
  license: "public-domain";
}

export const PASSAGES: readonly Passage[] = [
  {
    id: "pride-and-prejudice-1",
    body: "It is a truth universally acknowledged, that a single man in possession of a good fortune, must be in want of a wife.",
    source: "Pride and Prejudice, Jane Austen (https://www.gutenberg.org/ebooks/1342)",
    license: "public-domain",
  },
  {
    id: "a-tale-of-two-cities-1",
    body: "It was the best of times, it was the worst of times, it was the age of wisdom, it was the age of foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of Darkness, it was the spring of hope, it was the winter of despair.",
    source: "A Tale of Two Cities, Charles Dickens (https://www.gutenberg.org/ebooks/98)",
    license: "public-domain",
  },
  {
    id: "moby-dick-1",
    body: "Call me Ishmael. Some years ago-never mind how long precisely-having little or no money in my purse, and nothing particular to interest me on shore, I thought I would sail about a little and see the watery part of the world.",
    source: "Moby-Dick, Herman Melville (https://www.gutenberg.org/ebooks/2701)",
    license: "public-domain",
  },
  {
    id: "anna-karenina-1",
    body: "Happy families are all alike; every unhappy family is unhappy in its own way. Everything was in confusion in the Oblonskys' house.",
    source: "Anna Karenina, Leo Tolstoy, translated by Constance Garnett (https://www.gutenberg.org/ebooks/1399)",
    license: "public-domain",
  },
  {
    id: "alice-in-wonderland-1",
    body: "Alice was beginning to get very tired of sitting by her sister on the bank, and of having nothing to do: once or twice she had peeped into the book her sister was reading, but it had no pictures or conversations in it, 'and what is the use of a book,' thought Alice 'without pictures or conversations?'",
    source: "Alice's Adventures in Wonderland, Lewis Carroll (https://www.gutenberg.org/ebooks/11)",
    license: "public-domain",
  },
  {
    id: "huckleberry-finn-1",
    body: "You don't know about me without you have read a book by the name of The Adventures of Tom Sawyer; but that ain't no matter.",
    source: "Adventures of Huckleberry Finn, Mark Twain (https://www.gutenberg.org/ebooks/76)",
    license: "public-domain",
  },
  {
    id: "the-great-gatsby-1",
    body: "In my younger and more vulnerable years my father gave me some advice that I've been turning over in my mind ever since. \"Whenever you feel like criticizing any one,\" he said, \"just remember that all the people in this world haven't had the advantages that you've had.\"",
    source: "The Great Gatsby, F. Scott Fitzgerald (https://www.gutenberg.org/ebooks/64317)",
    license: "public-domain",
  },
  {
    id: "frankenstein-1",
    body: "You will rejoice to hear that no disaster has accompanied the commencement of an enterprise which you have regarded with such evil forebodings. I arrived here yesterday, and my first task is to assure my dear sister of my welfare and increasing confidence in the success of my undertaking.",
    source: "Frankenstein, Mary Shelley (https://www.gutenberg.org/ebooks/84)",
    license: "public-domain",
  },
  {
    id: "jane-eyre-1",
    body: "There was no possibility of taking a walk that day. We had been wandering, indeed, in the leafless shrubbery an hour in the morning; but since dinner (Mrs. Reed, when there was no company, dined early) the cold winter wind had brought with it clouds so sombre, and a rain so penetrating, that further out-door exercise was now out of the question.",
    source: "Jane Eyre, Charlotte Bronte (https://www.gutenberg.org/ebooks/1260)",
    license: "public-domain",
  },
  {
    id: "dorian-gray-1",
    body: "The studio was filled with the rich odour of roses, and when the light summer wind stirred amidst the trees of the garden, there came through the open door the heavy scent of the lilac, or the more delicate perfume of the pink-flowering thorn.",
    source: "The Picture of Dorian Gray, Oscar Wilde (https://www.gutenberg.org/ebooks/174)",
    license: "public-domain",
  },
  {
    id: "wizard-of-oz-1",
    body: "Dorothy lived in the midst of the great Kansas prairies, with Uncle Henry, who was a farmer, and Aunt Em, who was the farmer's wife.",
    source: "The Wonderful Wizard of Oz, L. Frank Baum (https://www.gutenberg.org/ebooks/55)",
    license: "public-domain",
  },
];
