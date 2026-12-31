import Mathlib.Data.Real.Basic
import Mathlib.Algebra.Order.BigOperators.Ring.Finset
import Mathlib.Tactic.Linarith
import Mathlib.Tactic.FieldSimp
import Mathlib.Tactic.Ring

/-!
# Feasibility of a missing histogram cutoff

The finite population is indexed by an arbitrary finite type. Bin assignment
is fixed. A witness need not be representable as machine floats. In each
box, lower endpoints can be strict and upper endpoints are inclusive.
-/
open Finset
namespace BucketBracket

variable {ι : Type*} [Fintype ι]

/-- Each observation is in its assigned bin. -/
def Fits (a b : ι → ℝ) (strict : ι → Prop) (x : ι → ℝ) : Prop :=
  ∀ i, a i ≤ x i ∧ x i ≤ b i ∧ (strict i → a i < x i)

/-- Nonempty bins, including the special case [0,0]. -/
def Valid (a b : ι → ℝ) (strict : ι → Prop) : Prop :=
  ∀ i, a i ≤ b i ∧ (strict i → a i < b i)

variable {a b x : ι → ℝ} {strict : ι → Prop}

theorem Fits.low (h : Fits a b strict x) : (∑ i, a i) ≤ ∑ i, x i :=
  sum_le_sum fun i _ => (h i).1

theorem Fits.high (h : Fits a b strict x) : (∑ i, x i) ≤ ∑ i, b i :=
  sum_le_sum fun i _ => (h i).2.1

theorem Fits.open_low (h : Fits a b strict x) (used : ∃ i, strict i) :
    (∑ i, a i) < ∑ i, x i := by
  obtain ⟨j, hj⟩ := used
  exact sum_lt_sum (fun i _ => (h i).1) ⟨j, mem_univ j, (h j).2.2 hj⟩

theorem mix_total (a b : ι → ℝ) (r : ℝ) :
    (∑ i, (a i + r * (b i - a i))) = (∑ i, a i) + r * ((∑ i, b i) - ∑ i, a i) := by
  rw [sum_add_distrib, ← mul_sum, sum_sub_distrib]

/-- The exact sum criterion is sufficient as well as necessary. A common
mixing parameter realizes every interior total. -/
theorem exact_sum (valid : Valid a b strict) (t : ℝ) :
    (∃ x, Fits a b strict x ∧ (∑ i, x i) = t) ↔
    (∑ i, a i) ≤ t ∧ t ≤ (∑ i, b i) ∧ ((∃ i, strict i) → (∑ i, a i) < t) := by
  constructor
  · rintro ⟨x, hx, rfl⟩
    exact ⟨hx.low, hx.high, hx.open_low⟩
  · rintro ⟨hl, hu, ho⟩
    rcases hl.eq_or_lt with he | hs
    · refine ⟨a, fun i => ⟨le_rfl, (valid i).1, ?_⟩, he⟩
      intro hi
      exact absurd he (ho ⟨i, hi⟩).ne
    let d := (∑ i, b i) - ∑ i, a i
    let r := (t - ∑ i, a i) / d
    have hd : 0 < d := sub_pos.mpr (hs.trans_le hu)
    have hr : 0 < r := div_pos (sub_pos.mpr hs) hd
    have hr1 : r ≤ 1 := (div_le_one hd).2 (by dsimp [d]; linarith)
    refine ⟨fun i => a i + r * (b i - a i), ?_, ?_⟩
    · intro i
      have hm := sub_nonneg.mpr (valid i).1
      refine ⟨le_add_of_nonneg_right (mul_nonneg hr.le hm), ?_, fun h =>
        lt_add_of_pos_right _ (mul_pos hr (sub_pos.mpr ((valid i).2 h)))⟩
      have := mul_le_mul_of_nonneg_right hr1 hm
      change a i + r * (b i - a i) ≤ b i
      rw [one_mul] at this
      exact (add_le_of_le_sub_left this)
    · rw [mix_total]
      change (∑ i, a i) + ((t - ∑ i, a i) / d) * d = t
      rw [div_mul_cancel₀ _ hd.ne']
      ring

/-- Closed uncertainty on a measured sum. The uppermost available total
works, including an exact singleton. -/
theorem interval_sum (valid : Valid a b strict) {lo hi : ℝ} (ord : lo ≤ hi) :
    (∃ x, Fits a b strict x ∧ lo ≤ (∑ i, x i) ∧ (∑ i, x i) ≤ hi) ↔
    (∑ i, a i) ≤ hi ∧ lo ≤ (∑ i, b i) ∧ ((∃ i, strict i) → (∑ i, a i) < hi) := by
  constructor
  · rintro ⟨x, hx, hl, hu⟩
    exact ⟨hx.low.trans hu, hl.trans hx.high, fun op => (hx.open_low op).trans_le hu⟩
  · rintro ⟨ha, hb, h⟩
    have top : Fits a b strict b := fun i => ⟨(valid i).1, le_rfl, (valid i).2⟩
    let t := min hi (∑ i, b i)
    have ok : (∑ i, a i) ≤ t ∧ t ≤ (∑ i, b i) ∧
        ((∃ i, strict i) → (∑ i, a i) < t) :=
      ⟨le_min ha top.low, min_le_right _ _, fun op => lt_min (h op) (top.open_low op)⟩
    obtain ⟨x, hx, he⟩ := (exact_sum valid t).2 ok
    exact ⟨x, hx, he.symm ▸ (show lo ≤ t from le_min ord hb),
      he.symm ▸ (show t ≤ hi from min_le_left _ _)⟩


section Threshold
variable [DecidableEq ι]

def splitLo (a : ι → ℝ) (g : Finset ι) (t : ℝ) (i : ι) :=
  if i ∈ g then a i else max (a i) t

def splitHi (b : ι → ℝ) (g : Finset ι) (t : ℝ) (i : ι) :=
  if i ∈ g then min (b i) t else b i

def splitOpen (strict : ι → Prop) (g : Finset ι) (i : ι) := strict i ∨ i ∉ g

omit [Fintype ι] in
theorem split_iff (g : Finset ι) (t : ℝ) (origin : ∀ i, ¬ strict i → a i ≤ t) :
    Fits (splitLo a g t) (splitHi b g t) (splitOpen strict g) x ↔
    Fits a b strict x ∧ ∀ i, (i ∈ g ↔ x i ≤ t) := by
  constructor
  · intro h
    constructor
    · intro i
      have v := h i
      by_cases hg : i ∈ g
      · simp only [splitLo, splitHi, splitOpen, if_pos hg] at v
        exact ⟨v.1, le_trans v.2.1 (min_le_left _ _), fun z => v.2.2 (Or.inl z)⟩
      · simp only [splitLo, splitHi, splitOpen, if_neg hg] at v
        have hl := (max_lt_iff.mp (v.2.2 (Or.inr hg))).1
        exact ⟨hl.le, v.2.1, fun _ => hl⟩
    · intro i
      have v := h i
      by_cases hg : i ∈ g
      · simp only [splitHi, if_pos hg] at v
        exact ⟨fun _ => v.2.1.trans (min_le_right _ _), fun _ => hg⟩
      · simp only [splitLo, splitOpen, if_neg hg] at v
        have ht := (max_lt_iff.mp (v.2.2 (Or.inr hg))).2
        exact ⟨fun z => False.elim (hg z), fun z => False.elim ((not_le.mpr ht) z)⟩
  · rintro ⟨h, k⟩ i
    by_cases hg : i ∈ g
    · simp only [splitLo, splitHi, splitOpen, if_pos hg]
      exact ⟨(h i).1, le_min (h i).2.1 ((k i).1 hg),
        fun z => (h i).2.2 (z.resolve_right (not_not.mpr hg))⟩
    · simp only [splitLo, splitHi, splitOpen, if_neg hg]
      have ha : a i < x i := by
        by_cases hs : strict i
        · exact (h i).2.2 hs
        · exact lt_of_le_of_lt (origin i hs) (lt_of_not_ge (fun z => hg ((k i).2 z)))
      have ht : t < x i := lt_of_not_ge (fun z => hg ((k i).2 z))
      have hm := max_lt_iff.mpr ⟨ha, ht⟩
      exact ⟨hm.le, (h i).2.1, fun _ => hm⟩

/-- Exact test for a proposed allocation of successes among all events.
Closed lower edges must be at most t, as for nonnegative times and [0,b]. -/
theorem threshold (g : Finset ι) (t : ℝ) (origin : ∀ i, ¬ strict i → a i ≤ t)
    (valid : Valid (splitLo a g t) (splitHi b g t) (splitOpen strict g))
    {lo hi : ℝ} (ord : lo ≤ hi) :
    (∃ x, Fits a b strict x ∧ (∀ i, (i ∈ g ↔ x i ≤ t)) ∧
      lo ≤ (∑ i, x i) ∧ (∑ i, x i) ≤ hi) ↔
    (∑ i, splitLo a g t i) ≤ hi ∧ lo ≤ (∑ i, splitHi b g t i) ∧
      ((∃ i, splitOpen strict g i) → (∑ i, splitLo a g t i) < hi) := by
  rw [← interval_sum valid ord]
  simp only [split_iff g t origin, and_assoc]

end Threshold


/-- Spend strictly positive excess on every missed event in the split bin. -/
theorem misses (s : Finset ι) (used : s.Nonempty) (x a : ι → ℝ) (l t : ℝ)
    (low : ∀ i, a i ≤ x i)
    (miss : ∀ i ∈ s, a i = l ∧ t < x i) :
    (∑ i, a i) + s.card * (t - l) < ∑ i, x i := by
  classical
  obtain ⟨j,hj⟩ := used
  let d := fun i => if i ∈ s then t - l else 0
  have ds : (∑ i, d i) = s.card * (t - l) := by
    simp [d, ← sum_filter, mul_sub]
  rw [← ds, ← sum_add_distrib]
  apply sum_lt_sum
  · intro i _
    by_cases hi : i ∈ s
    · simpa [d, hi, (miss i hi).1] using (miss i hi).2.le
    · simpa [d, hi] using low i
  · refine ⟨j, mem_univ j, ?_⟩
    simpa [d, hj, (miss j hj).1] using (miss j hj).2

/-- Each success in a finite split bin consumes at least r-t of the
downward slack from the all-maximal assignment. -/
theorem hits (s : Finset ι) (x b : ι → ℝ) (r t : ℝ)
    (high : ∀ i, x i ≤ b i)
    (hit : ∀ i ∈ s, b i = r ∧ x i ≤ t) :
    (∑ i, x i) + s.card * (r - t) ≤ ∑ i, b i := by
  classical
  let d := fun i => if i ∈ s then r - t else 0
  have ds : (∑ i, d i) = s.card * (r - t) := by
    simp [d, ← sum_filter, mul_sub]
  rw [← ds, ← sum_add_distrib]
  apply sum_le_sum
  intro i _
  by_cases hi : i ∈ s
  · simp only [d, if_pos hi, (hit i hi).1]
    linarith only [(hit i hi).2]
  · simpa [d, hi] using high i


/-- Cap the unbounded final bucket at the largest allowed nonnegative total.
A cap can equivalently be moved strictly above that endpoint. -/
theorem finite_tail (x : ι → ℝ) (hi : ℝ) (nonneg : ∀ i, 0 ≤ x i)
    (total : (∑ i, x i) ≤ hi) (j : ι) : x j ≤ hi :=
  le_trans (single_le_sum (fun i _ => nonneg i) (mem_univ j)) total

section Pooling
variable {A : ι → Type*} (allowed : (i : ι) → A i → Prop)
  (good : (i : ι) → A i → ℕ) (l u : ι → ℕ)

/-- Arbitrary populations on disjoint shards. No statistical independence
is required for this outer enclosure. -/
theorem pooled (bracket : ∀ i x, allowed i x → l i ≤ good i x ∧ good i x ≤ u i)
    (actual : ∀ i, A i) (ok : ∀ i, allowed i (actual i)) :
    (∑ i, l i) ≤ (∑ i, good i (actual i)) ∧ (∑ i, good i (actual i)) ≤ ∑ i, u i :=
  ⟨sum_le_sum fun i _ => (bracket i _ (ok i)).1,
   sum_le_sum fun i _ => (bracket i _ (ok i)).2⟩

/-- If the modeled populations are free to vary separately, then local
extrema can be realized together. For shared rounding histories, separate
per-interval enclosures can be a relaxation. -/
theorem pooled_extreme (ends : ∀ i, ∃ x, allowed i x ∧ good i x = l i) :
    ∃ actual : ∀ i, A i, (∀ i, allowed i (actual i)) ∧
      (∑ i, good i (actual i)) = ∑ i, l i := by
  choose f hf using ends
  exact ⟨f, fun i => (hf i).1, sum_congr rfl (fun i _ => (hf i).2)⟩

/-- A proposed rank is forced below a cutoff exactly when the accumulated
lower endpoints reach the rank. Sharpness needs attainable lower endpoints
and product feasibility across shards. -/
theorem rank_forced
    (below : ∀ i x, allowed i x → l i ≤ good i x)
    (ends : ∀ i, ∃ x, allowed i x ∧ good i x = l i) (k : ℕ) :
    (∀ actual : ∀ i, A i, (∀ i, allowed i (actual i)) →
      k ≤ ∑ i, good i (actual i)) ↔ k ≤ ∑ i, l i := by
  constructor
  · intro h
    obtain ⟨v, hv, he⟩ := pooled_extreme allowed good l ends
    exact (h v hv).trans he.le
  · intro h v hv
    exact h.trans (sum_le_sum fun i _ => below i _ (hv i))

theorem rank_possible
    (above : ∀ i x, allowed i x → good i x ≤ u i)
    (ends : ∀ i, ∃ x, allowed i x ∧ good i x = u i) (k : ℕ) :
    (∃ actual : ∀ i, A i, (∀ i, allowed i (actual i)) ∧
      k ≤ ∑ i, good i (actual i)) ↔ k ≤ ∑ i, u i := by
  constructor
  · rintro ⟨v, hv, h⟩
    exact h.trans (sum_le_sum fun i _ => above i _ (hv i))
  · intro h
    obtain ⟨v, hv, he⟩ := pooled_extreme allowed good u ends
    exact ⟨v, hv, h.trans he.ge⟩
end Pooling


/-- A symmetric relative enclosure. The factor f is at most one. -/
def Encloses (f total shown : ℝ) : Prop :=
  0 ≤ total ∧ 0 ≤ shown ∧ f * total ≤ shown ∧ f * shown ≤ total

namespace Encloses
variable {f g x y z v w u : ℝ}

theorem widen (h : Encloses f x y) (fg : g ≤ f) : Encloses g x y :=
  ⟨h.1, h.2.1, (mul_le_mul_of_nonneg_right fg h.1).trans h.2.2.1,
   (mul_le_mul_of_nonneg_right fg h.2.1).trans h.2.2.2⟩

theorem add (h : Encloses f x y) (j : Encloses f v w) :
    Encloses f (x + v) (y + w) := by
  refine ⟨add_nonneg h.1 j.1, add_nonneg h.2.1 j.2.1, ?_, ?_⟩
  · rw [mul_add]
    exact add_le_add h.2.2.1 j.2.2.1
  · rw [mul_add]
    exact add_le_add h.2.2.2 j.2.2.2

theorem chain (h : Encloses f x y) (j : Encloses g y z) (hf : 0 ≤ f) (hg : 0 ≤ g) :
    Encloses (f * g) x z := by
  refine ⟨h.1, j.2.1, ?_, ?_⟩
  · rw [mul_comm f g, mul_assoc]
    exact (mul_le_mul_of_nonneg_left h.2.2.1 hg).trans j.2.2.1
  · rw [mul_assoc]
    exact (mul_le_mul_of_nonneg_left j.2.2.2 hf).trans h.2.2.2

theorem of_relative (hu1 : u ≤ 1) (hx : 0 ≤ x)
    (lower : (1-u)*x ≤ y) (upper : y ≤ (1+u)*x) : Encloses (1-u) x y := by
  have h := sub_nonneg.mpr hu1
  refine ⟨hx, (mul_nonneg h hx).trans lower, lower, ?_⟩
  apply (mul_le_mul_of_nonneg_left upper h).trans
  rw [← mul_assoc]
  exact mul_le_of_le_one_left hx (by nlinarith [sq_nonneg u])

theorem recover (h : Encloses f x y) (hf : 0 < f) :
    f*y ≤ x ∧ x ≤ y/f :=
  ⟨h.2.2.2, (le_div_iff₀ hf).mpr ((mul_comm x f).le.trans h.2.2.1)⟩

end Encloses

/-- Nonnegative observed leaves, binary rounded addition, internal node
count n. Exact zeros can be omitted. A nonempty ordinary accumulation of
N observations has at most N-1 such additions. -/
inductive Tree (u : ℝ) : ℕ → ℝ → ℝ → Prop where
  | leaf {x : ℝ} (hx : 0 ≤ x) : Tree u 0 x x
  | join {m n : ℕ} {x y a b z : ℝ}
      (left : Tree u m x a) (right : Tree u n y b)
      (lo : (1-u)*(a+b) ≤ z) (hi : z ≤ (1+u)*(a+b)) :
      Tree u (m+n+1) (x+y) z

/-- The rounding envelope is independent of the order of additions.
This is a real-analysis result under the stated per-addition error bound. -/
theorem tree_bound {u x y : ℝ} {n : ℕ} (tree : Tree u n x y)
    (hu : 0 ≤ u) (hu1 : u ≤ 1) (small : n*u < 1) :
    Encloses (1-n*u) x y := by
  induction tree with
  | leaf hx => simpa [Encloses] using hx
  | @join m n x y a b z l r lo hi ihl ihr =>
    push_cast at small
    have hm : 0 ≤ (m : ℝ) := Nat.cast_nonneg m
    have hn : 0 ≤ (n : ℝ) := Nat.cast_nonneg n
    have um := mul_nonneg hm hu
    have un := mul_nonneg hn hu
    let f := 1-((m : ℝ)+n)*u
    have hf : 0 ≤ f := by dsimp [f]; nlinarith
    have ha : Encloses f x a :=
      (ihl (by nlinarith)).widen (by dsimp [f]; nlinarith)
    have hb : Encloses f y b :=
      (ihr (by nlinarith)).widen (by dsimp [f]; nlinarith)
    have added := ha.add hb
    have last := Encloses.of_relative hu1 added.2.1 lo hi
    refine (added.chain last hf (sub_nonneg.mpr hu1)).widen ?_
    push_cast
    dsimp [f]
    nlinarith [mul_nonneg (add_nonneg hm hn) (sq_nonneg u)]

theorem reported_interval {u x y : ℝ} {n N : ℕ} (tree : Tree u n x y)
    (le : n ≤ N) (hu : 0 ≤ u) (hu1 : u ≤ 1) (small : N*u < 1) :
    (1-N*u)*y ≤ x ∧ x ≤ y/(1-N*u) := by
  have h := mul_le_mul_of_nonneg_right (Nat.cast_le.mpr le : (n : ℝ) ≤ N) hu
  have e := tree_bound tree hu hu1 (h.trans_lt small)
  exact (e.widen (show 1-(N : ℝ)*u ≤ 1-(n : ℝ)*u by linarith)).recover (sub_pos.mpr small)

/-- Subtract intervals, not a rounded floating point difference. -/
theorem since {a b c d x y : ℝ} (past : a ≤ x ∧ x ≤ b)
    (now : c ≤ y ∧ y ≤ d) (growing : x ≤ y) :
    max 0 (c-b) ≤ y-x ∧ y-x ≤ d-a :=
  ⟨max_le (sub_nonneg.mpr growing) (sub_le_sub now.1 past.2),
   sub_le_sub now.2 past.1⟩


/-- Local rank ceiling. For an observation y at position j in a bin, take
s to be the suffix from j through the end of the bin. -/
theorem rank_upper (s : Finset ι) (used : s.Nonempty) (x a : ι → ℝ)
    (l y hi : ℝ) (low : ∀ i, a i ≤ x i) (top : (∑ i, x i) ≤ hi)
    (suffix : ∀ i ∈ s, a i = l ∧ y ≤ x i) :
    y ≤ l + (hi - ∑ i, a i) / s.card := by
  classical
  let d := fun i => if i ∈ s then y - l else 0
  have ds : (∑ i, d i) = s.card * (y - l) := by
    simp [d, ← sum_filter, mul_sub]
  have mass : (∑ i, a i) + s.card * (y - l) ≤ hi := by
    rw [← ds, ← sum_add_distrib]
    refine le_trans (sum_le_sum ?_) top
    intro i _
    by_cases h : i ∈ s
    · simpa [d, h, (suffix i h).1] using (suffix i h).2
    · simpa [d, h] using low i
  have hp : 0 < (s.card : ℝ) := Nat.cast_pos.mpr (card_pos.mpr used)
  have h : y-l ≤ (hi - ∑ i, a i) / s.card := by
    rw [le_div_iff₀ hp, mul_comm]
    exact le_sub_iff_add_le'.mpr mass
  exact sub_le_iff_le_add'.mp h

/-- Dual bound using the prefix ending at j and the maximum mass. -/
theorem rank_lower (s : Finset ι) (used : s.Nonempty) (x b : ι → ℝ)
    (r y lo : ℝ) (high : ∀ i, x i ≤ b i) (bot : lo ≤ ∑ i, x i)
    (pre : ∀ i ∈ s, b i = r ∧ x i ≤ y) :
    r - ((∑ i, b i) - lo) / s.card ≤ y := by
  have mass := (add_le_add bot (le_refl ((s.card : ℝ) * (r - y)))).trans (hits s x b r y high pre)
  have hp : 0 < (s.card : ℝ) := Nat.cast_pos.mpr (card_pos.mpr used)
  have h : r-y ≤ ((∑ i, b i)-lo)/s.card := by
    rw [le_div_iff₀ hp, mul_comm]
    exact le_sub_iff_add_le'.mpr mass
  linarith only [h]

/-- The next block of additions starts from the stored value a. The
true total x of just the new observations excludes that starting value. -/
theorem increment_interval {u a x b : ℝ} {n N : ℕ}
    (tree : Tree u n (a+x) b) (hx : 0 ≤ x)
    (le : n ≤ N) (hu : 0 ≤ u) (hu1 : u ≤ 1) (small : N*u < 1) :
    max 0 ((1-N*u)*b - a) ≤ x ∧ x ≤ b/(1-N*u) - a := by
  obtain ⟨lo, hi⟩ := reported_interval tree le hu hu1 small
  exact ⟨max_le hx (by linarith), by linarith⟩

/-- A block starts at a stored value. Each addition makes an error
of at most e, measured in the same units as the observations. -/
inductive Block (a e : ℝ) : ℕ → ℝ → ℝ → Prop where
  | start : Block a e 0 0 a
  | step {n : ℕ} {x y d z : ℝ} (prev : Block a e n x y)
      (lo : y+d-e ≤ z) (hi : z ≤ y+d+e) :
      Block a e (n+1) (x+d) z

theorem block_interval {a e x b : ℝ} {k : ℕ} (run : Block a e k x b) :
    b-a-k*e ≤ x ∧ x ≤ b-a+k*e := by
  induction run with
  | start => simp
  | step prev lo hi ih =>
    push_cast
    constructor <;> linarith [ih.1, ih.2]

end BucketBracket
