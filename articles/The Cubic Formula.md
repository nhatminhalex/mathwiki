Category: Algebra
# The Cubic Formula

The **Cubic Formula** provides the roots of a general cubic equation. While much more daunting than the quadratic formula, it is a fundamental result in classical algebra.

## The General Equation
A cubic equation is defined as:
$$ax^3 + bx^2 + cx + d = 0$$

To solve this, we typically first divide by $a$ and perform a substitution to reach the **depressed cubic** form:
$$t^3 + pt + q = 0$$

## The Formula (Cardano's Method)
For a depressed cubic $t^3 + pt + q = 0$, the real root is given by:

$$t = \sqrt[3]{-\frac{q}{2} + \sqrt{\frac{q^2}{4} + \frac{p^3}{27}}} + \sqrt[3]{-\frac{q}{2} - \sqrt{\frac{q^2}{4} + \frac{p^3}{27}}}$$

---

## Historical Note
The formula was first discovered by **Scipione del Ferro** and **Niccolò Fontana Tartaglia**, but it was popularized by **Gerolamo Cardano** in his 1545 book *Ars Magna*. This discovery was significant because it was the first major mathematical advancement that went beyond the knowledge of the ancient Greeks and Babylonians.

## Connections
* **[[The Quadratic Formula]]**: The cubic formula often requires solving a "quadratic sub-problem" during derivation.
* **[[Complex Numbers]]**: The formula famously produces square roots of negative numbers even when the final roots are real—this actually led to the discovery of imaginary numbers!
* **[[Algebra]]**: Part of the study of polynomial roots and Galois Theory.

---

### Key Properties
* A cubic equation always has at least **one** real root.
* The "Discriminant" for the cubic determines if you have three distinct real roots, one real root, or repeated roots.