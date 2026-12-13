// histrows is how many rows hist keeps, 2^13: past it the oldest
// histdrop, an eighth, are dropped at once, as tmux drops a tenth of its
// own.
const histrows, histdrop = 8192, 1024
