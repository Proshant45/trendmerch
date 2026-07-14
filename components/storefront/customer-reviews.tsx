"use client";

import React, { useState, useEffect } from "react";
import { Star, CheckCircle, MessageSquare, X } from "lucide-react";
import { toast } from "sonner";
import { checkCustomerAuth } from "@/features/auth/actions/customer-session";
import { getMyOrders } from "@/lib/api/customer";
import { listServiceReviews, submitServiceReview, submitProductReview } from "@/lib/api/reviews";

interface Review {
  id: string;
  name: string;
  location: string;
  rating: number;
  date: string;
  product?: string;
  text: string;
  verified: boolean;
}

const mockReviews: Review[] = [
  {
    id: "rev-1",
    name: "Fahim Rahman",
    location: "Dhaka",
    rating: 5,
    date: "2 days ago",
    product: "Neon Rickshaw tee — Drop 01",
    text: "The 240 GSM fabric feels genuinely premium. Print is sharp and holds up under direct light. Will buy the next drop.",
    verified: true,
  },
  {
    id: "rev-2",
    name: "Sadia Islam",
    location: "Chittagong",
    rating: 5,
    date: "1 week ago",
    product: "Neon Rickshaw tee — Drop 01",
    text: "Courier delivery to Chittagong was steady. Got my preorder in 12 days as promised. The fit is the oversized silhouette I wanted.",
    verified: true,
  },
  {
    id: "rev-3",
    name: "Tahmid Zaman",
    location: "Sylhet",
    rating: 5,
    date: "3 days ago",
    product: "Rickshaw Art Canvas tee",
    text: "Ready-stock dispatch is fast. Ordered Tuesday evening, received it by Thursday noon. Packing was neat and the print is clean.",
    verified: true,
  },
  {
    id: "rev-4",
    name: "Afrin Ahmed",
    location: "Dhaka",
    rating: 4,
    date: "2 weeks ago",
    product: "Neon Rickshaw tee — Drop 01",
    text: "Print quality is solid — no fading or cracking after a few washes. One star off only because courier was a day late, but the shirt itself is excellent.",
    verified: true,
  },
  {
    id: "rev-5",
    name: "Ishraq Al-Hadi",
    location: "Rajshahi",
    rating: 5,
    date: "1 month ago",
    product: "Neon Rickshaw tee — Drop 01",
    text: "The design details are well considered. The neck ribbing is tight and won't stretch out easily. Holds the Bangladesh-inspired theme well.",
    verified: true,
  },
  {
    id: "rev-6",
    name: "Nafees Mahmud",
    location: "Dhaka",
    rating: 5,
    date: "3 weeks ago",
    product: "Rickshaw Art Canvas tee",
    text: "Glad to support a homegrown brand that matches international streetwear quality. Recommended for heavy-cotton lovers.",
    verified: true,
  },
];

function ReviewCard({ review }: { review: Review }) {
  return (
    <article className="review-card flex h-full flex-col rounded-xl bg-card p-4 ring-1 ring-foreground/10 sm:p-6">
      <div className="flex items-center justify-between gap-4">
        <div className="flex items-center gap-0.5" aria-label={`${review.rating} out of 5 stars`}>
          {[...Array(5)].map((_, index) => (
            <Star
              key={index}
              className={`size-4 ${
                index < review.rating
                  ? "fill-brand-accent text-brand-accent"
                  : "text-muted-foreground/30"
              }`}
              aria-hidden
            />
          ))}
        </div>
        <span className="shrink-0 text-xs font-medium text-muted-foreground">
          {review.date}
        </span>
      </div>

      <p className="mt-5 flex-1 text-pretty text-sm font-medium leading-6 text-foreground sm:text-base sm:leading-7">
        &ldquo;{review.text}&rdquo;
      </p>

      <div className="mt-6 border-t border-border pt-4">
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <div className="flex items-center gap-1.5">
              <span className="truncate text-sm font-semibold text-foreground">
                {review.name}
              </span>
              {review.verified ? (
                <CheckCircle
                  className="size-4 shrink-0 text-brand-accent-ink"
                  aria-label="Verified buyer"
                />
              ) : null}
            </div>
            <span className="mt-0.5 block text-xs text-muted-foreground">
              {review.location}, Bangladesh
            </span>
          </div>
        </div>
        <div className="mt-3 flex items-start gap-2 text-xs leading-5 text-muted-foreground">
          <MessageSquare className="mt-0.5 size-3.5 shrink-0" aria-hidden />
          <span>{review.product ? `Purchased: ${review.product}` : "Store experience"}</span>
        </div>
      </div>
    </article>
  );
}

export default function CustomerReviews() {
  const [filter, setFilter] = useState<"all" | "5star" | "verified">("all");
  const [reviews, setReviews] = useState<Review[]>(mockReviews);
  const [token, setToken] = useState<string | null>(null);
  const [isReviewModalOpen, setIsReviewModalOpen] = useState(false);
  const [newReview, setNewReview] = useState({
    rating: 5,
    text: "",
    name: "",
    location: "",
  });

  const [purchasedProducts, setPurchasedProducts] = useState<{ id: string; name: string }[]>([]);
  const [hasCompletedOrder, setHasCompletedOrder] = useState<boolean>(false);
  const [reviewType, setReviewType] = useState<"service" | "product">("service");
  const [selectedProductId, setSelectedProductId] = useState<string>("");

  // Fetch approved reviews from backend
  useEffect(() => {
    async function loadReviews() {
      try {
        const res = await listServiceReviews(1, 20);
        if (res && res.data && res.data.length > 0) {
          const apiReviews: Review[] = res.data.map((r) => ({
            id: r.id,
            name: r.customer_name,
            location: r.location || "Dhaka",
            rating: r.rating,
            date: new Date(r.created_at).toLocaleDateString("en-US", {
              year: "numeric",
              month: "short",
              day: "numeric",
            }),
            text: r.comment,
            verified: true,
          }));
          setReviews([...apiReviews, ...mockReviews]);
        }
      } catch (err) {
        console.error("Failed to load customer reviews from backend:", err);
      }
    }
    loadReviews();
  }, []);

  const filteredReviews = reviews.filter((review) => {
    if (filter === "5star") return review.rating === 5;
    if (filter === "verified") return review.verified;
    return true;
  });

  const handleRatingSelect = (ratingValue: number) => {
    setNewReview((prev) => ({ ...prev, rating: ratingValue }));
  };

  const handleInputChange = (
    e: React.ChangeEvent<HTMLTextAreaElement | HTMLInputElement>
  ) => {
    const { name, value } = e.target;
    setNewReview((prev) => ({ ...prev, [name]: value }));
  };

  const handleOpenModal = async () => {
    try {
      const authInfo = await checkCustomerAuth();
      if (authInfo.authenticated && authInfo.token && authInfo.user) {
        setToken(authInfo.token);

        // Fetch their orders to verify purchase requirement and extract products
        const ordersRes = await getMyOrders(authInfo.token, 1, 100);
        const completedOrders = (ordersRes.data || []).filter(
          (o) => o.order_status === "delivered" || o.order_status === "completed"
        );

        if (completedOrders.length === 0) {
          setHasCompletedOrder(false);
          setPurchasedProducts([]);
        } else {
          setHasCompletedOrder(true);
          const productsMap = new Map<string, string>();
          completedOrders.forEach((order) => {
            order.items?.forEach((item) => {
              if (item.product_id && item.product_name_snapshot) {
                productsMap.set(item.product_id, item.product_name_snapshot);
              }
            });
          });
          const prods = Array.from(productsMap.entries()).map(([id, name]) => ({ id, name }));
          setPurchasedProducts(prods);
          if (prods.length > 0) {
            setSelectedProductId(prods[0].id);
          }
        }

        setNewReview({
          rating: 5,
          text: "",
          name: authInfo.user.name || "",
          location: authInfo.user.default_district || "",
        });
        setReviewType("service");
        setIsReviewModalOpen(true);
      } else {
        toast.error("Authentication Required", {
          description: "Please log in to submit a review.",
        });
      }
    } catch (err) {
      console.error(err);
      toast.error("Error Checking Session", {
        description: "Could not retrieve your account session. Please try logging in again.",
      });
    }
  };

  const handleSubmitReview = async (e: React.FormEvent) => {
    e.preventDefault();
    const comment = newReview.text.trim();
    if (!comment) {
      toast.error("Missing Feedback", {
        description: "Please write a comment.",
      });
      return;
    }

    if (!token) {
      toast.error("Session Expired", {
        description: "Please log in again.",
      });
      return;
    }

    try {
      if (reviewType === "product") {
        if (!selectedProductId) {
          toast.error("Missing Product", {
            description: "Please select a product to review.",
          });
          return;
        }
        await submitProductReview(token, selectedProductId, {
          rating: newReview.rating,
          comment: comment,
          customer_name: newReview.name,
          location: newReview.location,
        });
      } else {
        await submitServiceReview(token, {
          rating: newReview.rating,
          comment: comment,
          customer_name: newReview.name,
          location: newReview.location,
        });
      }

      toast.success("Feedback Submitted!", {
        description: "Your review is in our moderation queue and will go live once approved.",
      });
      setNewReview({
        rating: 5,
        text: "",
        name: "",
        location: "",
      });
      setIsReviewModalOpen(false);
    } catch (err) {
      toast.error("Submission Failed", {
        description: err instanceof Error ? err.message : "Failed to submit review.",
      });
    }
  };

  return (
    <section id="reviews" className="py-16 md:py-24 border-b border-border scroll-mt-16 bg-muted/30">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div className="mb-8 flex flex-col justify-between gap-6 md:flex-row md:items-end">
          <div className="space-y-2">
            <h2 className="text-2xl sm:text-3xl font-bold tracking-tight text-foreground text-balance">
              Heard on the streets
            </h2>
            <p className="text-muted-foreground text-xs sm:text-sm max-w-lg text-pretty">
              Feedback from customers across Bangladesh who ordered TrendMerch products and drops.
            </p>
          </div>
          <button
            onClick={handleOpenModal}
            type="button"
            className="inline-flex min-h-11 items-center justify-center self-start rounded-lg bg-primary px-4 text-sm font-semibold text-primary-foreground transition-colors duration-200 hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2 md:self-auto"
          >
            Write feedback
          </button>
        </div>

        <div className="mb-6 flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
          <div className="flex flex-wrap gap-2" aria-label="Filter customer reviews">
            <button
              onClick={() => setFilter("all")}
              aria-pressed={filter === "all"}
              className={`min-h-11 rounded-lg px-4 text-sm font-semibold transition-colors duration-200 ${
                filter === "all"
                  ? "bg-brand-accent text-white"
                  : "bg-muted text-muted-foreground ring-1 ring-border hover:text-foreground hover:ring-foreground/25"
              }`}
            >
              All ({reviews.length})
            </button>
            <button
              onClick={() => setFilter("5star")}
              aria-pressed={filter === "5star"}
              className={`min-h-11 rounded-lg px-4 text-sm font-semibold transition-colors duration-200 ${
                filter === "5star"
                  ? "bg-brand-accent text-white"
                  : "bg-muted text-muted-foreground ring-1 ring-border hover:text-foreground hover:ring-foreground/25"
              }`}
            >
              5 Stars ({reviews.filter((r) => r.rating === 5).length})
            </button>
            <button
              onClick={() => setFilter("verified")}
              aria-pressed={filter === "verified"}
              className={`min-h-11 rounded-lg px-4 text-sm font-semibold transition-colors duration-200 ${
                filter === "verified"
                  ? "bg-brand-accent text-white"
                  : "bg-muted text-muted-foreground ring-1 ring-border hover:text-foreground hover:ring-foreground/25"
              }`}
            >
              Verified buyers ({reviews.filter((r) => r.verified).length})
            </button>
          </div>
          <p className="text-xs text-muted-foreground" aria-live="polite">
            Showing {filteredReviews.length} {filteredReviews.length === 1 ? "review" : "reviews"}
          </p>
        </div>

        {filteredReviews.length > 0 ? (
          <div
            className="review-marquee rounded-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-accent-ink focus-visible:ring-offset-2"
            tabIndex={0}
            aria-label="Customer reviews. Animation pauses while this section is focused."
          >
            <div className="review-marquee-track" key={filter}>
              <ul className="review-marquee-group" role="list">
                {filteredReviews.map((review) => (
                  <li key={review.id}>
                    <ReviewCard review={review} />
                  </li>
                ))}
              </ul>
              <ul className="review-marquee-group review-marquee-copy" aria-hidden="true">
                {filteredReviews.map((review) => (
                  <li key={`${review.id}-copy`}>
                    <ReviewCard review={review} />
                  </li>
                ))}
              </ul>
            </div>
          </div>
        ) : (
          <div className="rounded-xl bg-card px-5 py-10 text-center ring-1 ring-foreground/10">
            <p className="text-sm font-semibold text-foreground">No reviews match this filter yet.</p>
            <p className="mt-1 text-sm text-muted-foreground">Try another view to hear from more customers.</p>
          </div>
        )}
        {/* Write a Review Modal */}
        {isReviewModalOpen && (
          <div className="fixed inset-0 z-50 bg-background/90 backdrop-blur-md flex items-center justify-center p-4 overflow-y-auto">
            <div className="relative my-8 w-full max-w-md rounded-xl bg-card p-6 ring-1 ring-foreground/10">
              {/* Close Button */}
              <button
                onClick={() => setIsReviewModalOpen(false)}
                className="absolute right-4 top-4 flex min-h-11 min-w-11 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-muted hover:text-brand-accent-ink"
                aria-label="Close review editor"
              >
                <X className="h-5 w-5" />
              </button>

              {/* Title */}
              <div className="mb-6">
                <h2 className="text-lg font-semibold tracking-tight text-foreground">
                  Share your experience
                </h2>
                <p className="mt-1 text-xs text-muted-foreground text-pretty">
                  Reviews are published after a short moderation check.
                </p>
              </div>

              {/* Form */}
              {!hasCompletedOrder ? (
                <div className="space-y-6">
                  <div className="p-4 rounded-lg bg-destructive/5 border border-destructive/25 space-y-1.5">
                    <p className="text-xs font-semibold text-foreground">
                      Verified customers only
                    </p>
                    <p className="text-muted-foreground font-medium text-xs leading-relaxed text-pretty">
                      You need at least one delivered or completed order to leave feedback. If you have an order in progress, please check back once it arrives.
                    </p>
                  </div>
                  <button
                    type="button"
                    onClick={() => setIsReviewModalOpen(false)}
                    className="w-full py-3 bg-muted hover:bg-secondary text-foreground font-semibold text-xs uppercase tracking-[0.14em] rounded transition-all active:scale-[0.98] cursor-pointer"
                  >
                    Close window
                  </button>
                </div>
              ) : (
                <form onSubmit={handleSubmitReview} className="space-y-4">
                  {/* Feedback Type Option Selector */}
                  <div className="space-y-1.5">
                    <span className="block text-xs font-semibold text-muted-foreground">
                      Feedback type
                    </span>
                    <div className="grid grid-cols-2 gap-2">
                      <button
                        type="button"
                        onClick={() => setReviewType("service")}
                        className={`py-2 text-xs font-semibold uppercase tracking-[0.14em] rounded border transition-all ${
                          reviewType === "service"
                            ? "bg-brand-accent text-white border-brand-accent"
                            : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30"
                        }`}
                      >
                        Store service
                      </button>
                      <button
                        type="button"
                        onClick={() => setReviewType("product")}
                        disabled={purchasedProducts.length === 0}
                        className={`py-2 text-xs font-semibold uppercase tracking-[0.14em] rounded border transition-all ${
                          purchasedProducts.length === 0 ? "opacity-50 cursor-not-allowed" : ""
                        } ${
                          reviewType === "product"
                            ? "bg-brand-accent text-white border-brand-accent"
                            : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30"
                        }`}
                      >
                        Product
                      </button>
                    </div>
                  </div>

                  {/* Product Select Dropdown (shown only for product reviews) */}
                  {reviewType === "product" && purchasedProducts.length > 0 && (
                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="reviewerProduct" className="text-xs font-semibold text-muted-foreground">
                        Select product to review
                      </label>
                      <select
                        id="reviewerProduct"
                        value={selectedProductId}
                        onChange={(e) => setSelectedProductId(e.target.value)}
                        className="rounded bg-muted border border-border px-3 py-2.5 text-sm text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all cursor-pointer h-9"
                      >
                        {purchasedProducts.map((product) => (
                          <option key={product.id} value={product.id}>
                            {product.name}
                          </option>
                        ))}
                      </select>
                    </div>
                  )}

                  {/* Name & Location fields (editable overrides) */}
                  <div className="grid grid-cols-2 gap-4">
                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="reviewerName" className="text-xs font-semibold text-muted-foreground">
                        Display name
                      </label>
                      <input
                        type="text"
                        id="reviewerName"
                        name="name"
                        required
                        value={newReview.name}
                        onChange={handleInputChange}
                        className="rounded bg-muted border border-border px-3 py-2.5 text-sm text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                      />
                    </div>

                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="reviewerLocation" className="text-xs font-semibold text-muted-foreground">
                        Display location
                      </label>
                      <input
                        type="text"
                        id="reviewerLocation"
                        name="location"
                        required
                        value={newReview.location}
                        onChange={handleInputChange}
                        className="rounded bg-muted border border-border px-3 py-2.5 text-sm text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                      />
                    </div>
                  </div>

                  {/* Star Rating Select */}
                  <div className="space-y-1.5">
                    <span className="block text-xs font-semibold text-muted-foreground">
                      Select rating
                    </span>
                    <div className="flex items-center space-x-1.5">
                      {[1, 2, 3, 4, 5].map((star) => (
                        <button
                          key={star}
                          type="button"
                          onClick={() => handleRatingSelect(star)}
                          className="p-1 active:scale-95 transition-all cursor-pointer"
                          aria-label={`Rate ${star} star${star > 1 ? "s" : ""}`}
                        >
                          <Star
                            className={`h-6 w-6 ${
                              star <= newReview.rating
                                ? "fill-brand-accent text-brand-accent"
                                : "text-muted-foreground/30 hover:text-muted-foreground"
                            }`}
                          />
                        </button>
                      ))}
                    </div>
                  </div>

                  {/* Feedback text area */}
                  <div className="flex flex-col space-y-1.5">
                    <label htmlFor="reviewerText" className="text-xs font-semibold text-muted-foreground">
                      Review details
                    </label>
                    <textarea
                      id="reviewerText"
                      name="text"
                      required
                      rows={4}
                      value={newReview.text}
                      onChange={handleInputChange}
                      placeholder="Share feedback on product quality, materials, options, decoration, packaging, or delivery."
                      className="rounded bg-muted border border-border px-3 py-2.5 text-sm text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all resize-none"
                    />
                  </div>

                  {/* Submit CTA */}
                  <button
                    type="submit"
                    className="w-full mt-2 py-3 bg-brand-accent hover:bg-brand-accent-hover text-white font-semibold text-xs uppercase tracking-[0.14em] rounded transition-all active:scale-[0.98] cursor-pointer"
                  >
                    Publish feedback
                  </button>
                </form>
              )}
            </div>
          </div>
        )}
      </div>
    </section>
  );
}
