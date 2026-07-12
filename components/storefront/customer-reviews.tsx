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
    product: "Dhaka Cyberpunk Tee // Drop 01",
    text: "Yo, the 240 GSM heavy fabric feels premium af! The print is sharp and the neon green is super bright under UV light. Will definitely buy the next drop.",
    verified: true,
  },
  {
    id: "rev-2",
    name: "Sadia Islam",
    location: "Chittagong",
    rating: 5,
    date: "1 week ago",
    product: "Dhaka Cyberpunk Tee // Drop 01",
    text: "Fast courier delivery to CTG. Got my preorder exactly in 12 days. The fit is the perfect oversized silhouette I've been looking for in BD.",
    verified: true,
  },
  {
    id: "rev-3",
    name: "Tahmid Zaman",
    location: "Sylhet",
    rating: 5,
    date: "3 days ago",
    product: "Retro Rickshaw Oversized Tee",
    text: "Ready stock collection dispatch is insanely fast. Ordered on Tuesday evening, received it by Thursday noon. Best packaging ever!",
    verified: true,
  },
  {
    id: "rev-4",
    name: "Afrin Ahmed",
    location: "Dhaka",
    rating: 4,
    date: "2 weeks ago",
    product: "Dhaka Cyberpunk Tee // Drop 01",
    text: "Print quality is top-notch, doesn't fade or crack after washing. Dropped one star only because the delivery guy got late, but the shirt itself is a 10/10.",
    verified: true,
  },
  {
    id: "rev-5",
    name: "Ishraq Al-Hadi",
    location: "Rajshahi",
    rating: 5,
    date: "1 month ago",
    product: "Dhaka Cyberpunk Tee // Drop 01",
    text: "Honestly, the design details are insane. Love the Bangladesh-inspired cyberpunk theme. The neck ribbing is nice and tight, won't stretch out easily.",
    verified: true,
  },
  {
    id: "rev-6",
    name: "Nafees Mahmud",
    location: "Dhaka",
    rating: 5,
    date: "3 weeks ago",
    product: "Retro Rickshaw Oversized Tee",
    text: "Really glad to support a homegrown brand that matches international streetwear quality. Highly recommended for heavy cotton lovers.",
    verified: true,
  },
];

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
        <div className="flex flex-col md:flex-row md:items-end justify-between mb-12">
          {/* Section Header */}
          <div className="space-y-2">
            <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block">
              {"// Community Feedback"}
            </span>
            <h2 className="font-[family-name:var(--font-space-grotesk)] text-2xl sm:text-3xl font-black uppercase tracking-tight text-foreground">
              Heard on the Streets
            </h2>
            <p className="text-muted-foreground text-xs sm:text-sm max-w-lg">
              Real feedback from trendsetters across Bangladesh who copped our premium cyberpunk garments.
            </p>
          </div>

          {/* Interactive Filters */}
          <div className="mt-6 md:mt-0 flex flex-wrap gap-2">
            <button
              onClick={() => setFilter("all")}
              className={`px-4 py-2 text-xs font-black uppercase tracking-wider rounded-lg border transition-all duration-300 ${
                filter === "all"
                  ? "bg-brand-accent text-white border-brand-accent font-black"
                  : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground"
              }`}
            >
              All ({reviews.length})
            </button>
            <button
              onClick={() => setFilter("5star")}
              className={`px-4 py-2 text-xs font-black uppercase tracking-wider rounded-lg border transition-all duration-300 ${
                filter === "5star"
                  ? "bg-brand-accent text-white border-brand-accent font-black"
                  : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground"
              }`}
            >
              5 Stars ({reviews.filter((r) => r.rating === 5).length})
            </button>
            <button
              onClick={() => setFilter("verified")}
              className={`px-4 py-2 text-xs font-black uppercase tracking-wider rounded-lg border transition-all duration-300 ${
                filter === "verified"
                  ? "bg-brand-accent text-white border-brand-accent font-black"
                  : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30 hover:text-foreground"
              }`}
            >
              Verified Buyers ({reviews.filter((r) => r.verified).length})
            </button>

            <button
              onClick={handleOpenModal}
              type="button"
              className="px-4 py-2 text-xs font-black uppercase tracking-wider rounded-lg border border-border text-foreground bg-muted hover:border-brand-accent-ink hover:text-brand-accent-ink transition-all duration-300 active:scale-95 ml-auto cursor-pointer"
            >
              Write Feedback
            </button>
          </div>
        </div>

        {/* Reviews Grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {filteredReviews.map((review) => (
            <div
              key={review.id}
              className="group flex flex-col p-6 rounded-xl border border-border bg-card hover:border-brand-accent-ink/30 hover:shadow-md transition-all duration-500 ease-out"
            >
              {/* Rating and Date */}
              <div className="flex items-center justify-between mb-4">
                <div className="flex items-center space-x-0.5">
                  {[...Array(5)].map((_, i) => (
                    <Star
                      key={i}
                      className={`h-4.5 w-4.5 ${
                        i < review.rating
                          ? "fill-brand-accent text-brand-accent"
                          : "text-muted-foreground/30"
                      }`}
                    />
                  ))}
                </div>
                <span className="text-[10px] font-bold text-muted-foreground uppercase tracking-wider">
                  {review.date}
                </span>
              </div>

              {/* Review Text */}
              <p className="text-foreground text-xs sm:text-sm font-medium leading-relaxed mb-6 flex-grow italic">
                &ldquo;{review.text}&rdquo;
              </p>

              {/* Reviewer and Product Info */}
              <div className="border-t border-border pt-4 mt-auto">
                <div className="flex items-center justify-between">
                  <div>
                    <div className="flex items-center space-x-1.5">
                      <span className="font-mono text-xs font-black text-foreground uppercase tracking-wide">
                        {review.name}
                      </span>
                      {review.verified && (
                        <CheckCircle className="h-3.5 w-3.5 text-brand-accent-ink" />
                      )}
                    </div>
                    <span className="text-[10px] font-bold text-brand-accent-ink uppercase tracking-wider block mt-0.5">
                      {review.location}, BD
                    </span>
                  </div>
                </div>
                <div className="mt-3 inline-flex items-center space-x-1.5 bg-muted border border-border rounded px-2.5 py-1 text-[10px] text-muted-foreground font-bold">
                  <MessageSquare className="h-3 w-3 text-muted-foreground/60" />
                  <span>Purchased: {review.product}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
        {/* Write a Review Modal */}
        {isReviewModalOpen && (
          <div className="fixed inset-0 z-50 bg-background/90 backdrop-blur-md flex items-center justify-center p-4 overflow-y-auto">
            <div className="w-full max-w-md bg-card border border-border rounded-2xl p-6 relative shadow-2xl my-8">
              {/* Close Button */}
              <button
                onClick={() => setIsReviewModalOpen(false)}
                className="absolute right-6 top-6 text-muted-foreground hover:text-brand-accent-ink active:scale-95 transition-all p-1"
                aria-label="Close review editor"
              >
                <X className="h-5 w-5" />
              </button>

              {/* Title */}
              <div className="mb-6">
                <span className="text-[10px] font-black uppercase tracking-widest text-brand-accent-ink block mb-1">
                  {"// Voice of customer"}
                </span>
                <h2 className="font-[family-name:var(--font-space-grotesk)] text-lg font-black uppercase tracking-tight text-foreground">
                  Share Your Experience
                </h2>
              </div>

              {/* Form */}
              {!hasCompletedOrder ? (
                <div className="space-y-6">
                  <div className="p-4 rounded-lg bg-destructive/10 border border-destructive/25 text-destructive font-bold text-xs space-y-1.5">
                    <p className="uppercase tracking-wider">⚠️ Verified Customers Only</p>
                    <p className="text-muted-foreground font-medium normal-case leading-relaxed">
                      You must have at least one delivered or completed order to submit feedback. If you have an in-progress order, please check back once it is delivered!
                    </p>
                  </div>
                  <button
                    type="button"
                    onClick={() => setIsReviewModalOpen(false)}
                    className="w-full py-3 bg-muted hover:bg-zinc-200 text-foreground font-black text-xs uppercase tracking-widest rounded transition-all active:scale-[0.98] cursor-pointer"
                  >
                    Close Window
                  </button>
                </div>
              ) : (
                <form onSubmit={handleSubmitReview} className="space-y-4">
                  {/* Feedback Type Option Selector */}
                  <div className="space-y-1.5">
                    <span className="block text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                      Feedback Type
                    </span>
                    <div className="grid grid-cols-2 gap-2">
                      <button
                        type="button"
                        onClick={() => setReviewType("service")}
                        className={`py-2 text-xs font-bold uppercase tracking-wider rounded border transition-all ${
                          reviewType === "service"
                            ? "bg-brand-accent text-white border-brand-accent"
                            : "bg-muted text-muted-foreground border-border hover:border-brand-accent-ink/30"
                        }`}
                      >
                        Store Service
                      </button>
                      <button
                        type="button"
                        onClick={() => setReviewType("product")}
                        disabled={purchasedProducts.length === 0}
                        className={`py-2 text-xs font-bold uppercase tracking-wider rounded border transition-all ${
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
                      <label htmlFor="reviewerProduct" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                        Select Product to Review
                      </label>
                      <select
                        id="reviewerProduct"
                        value={selectedProductId}
                        onChange={(e) => setSelectedProductId(e.target.value)}
                        className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all cursor-pointer h-9"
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
                      <label htmlFor="reviewerName" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                        Display Name
                      </label>
                      <input
                        type="text"
                        id="reviewerName"
                        name="name"
                        required
                        value={newReview.name}
                        onChange={handleInputChange}
                        className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                      />
                    </div>

                    <div className="flex flex-col space-y-1.5">
                      <label htmlFor="reviewerLocation" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                        Display Location
                      </label>
                      <input
                        type="text"
                        id="reviewerLocation"
                        name="location"
                        required
                        value={newReview.location}
                        onChange={handleInputChange}
                        className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all"
                      />
                    </div>
                  </div>

                  {/* Star Rating Select */}
                  <div className="space-y-1.5">
                    <span className="block text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                      Select Rating
                    </span>
                    <div className="flex items-center space-x-1.5">
                      {[1, 2, 3, 4, 5].map((star) => (
                        <button
                          key={star}
                          type="button"
                          onClick={() => handleRatingSelect(star)}
                          className="p-1 active:scale-95 transition-all cursor-pointer"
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
                    <label htmlFor="reviewerText" className="text-[9px] font-black uppercase tracking-wider text-muted-foreground">
                      Review Details
                    </label>
                    <textarea
                      id="reviewerText"
                      name="text"
                      required
                      rows={4}
                      value={newReview.text}
                      onChange={handleInputChange}
                      placeholder="SHARE YOUR DETAILED FEEDBACK REGARDING FABRIC WEIGHT, PRINT RESOLUTION, FIT PROFILE OR SHIPPING COURIER SPEED..."
                      className="rounded bg-muted border border-border px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground focus:outline-none focus:border-brand-accent-ink focus:ring-1 focus:ring-brand-accent-ink transition-all resize-none"
                    />
                  </div>

                  {/* Submit CTA */}
                  <button
                    type="submit"
                    className="w-full mt-2 py-3 bg-brand-accent hover:bg-brand-accent-hover text-white font-black text-xs uppercase tracking-widest rounded transition-all active:scale-[0.98] cursor-pointer"
                  >
                    Publish Feedback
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
