; Sum 1..100 with a loop.
(setq i 1)
(setq s 0)
(while (<= i 100)
  (setq s (+ s i))
  (setq i (+ i 1)))
(print-int s)
(print-char #\newline)
