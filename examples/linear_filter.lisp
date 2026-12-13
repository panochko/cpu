; y[i] = 3*x[i] + 2*x[i-1] + x[i-2]. Neighboring elements are read repeatedly,
; so this algorithm shows how the cache works.
(defun x-at (x i)
  (if (< i 0)
      0
      (load (+ x (* i 4)))))

(setq x (array 64))
(setq n (read-int))
(setq i 0)
(while (< i n)
  (store (+ x (* i 4)) (read-int))
  (setq i (+ i 1)))

(setq i 0)
(while (< i n)
  (print-int (+ (* 3 (x-at x i))
                (* 2 (x-at x (- i 1)))
                (x-at x (- i 2))))
  (print-char #\space)
  (setq i (+ i 1)))
