package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call41(lat, lng float64) int {
	if lng < 102.307407 {
		if lat < 63.521722 {
			if lng < 95.855025 {
				if tzpolygon.Poly[2679].Contains(lat, lng) {
					return 242
				} else {
					return 252
				}
			} else if lat < 57.835661 {
				if lng < 99.081216 {
					if lat < 54.992631 {
						if lng < 97.468121 {
							if tzpolygon.Poly[2680].Contains(lat, lng) {
								return 242
							} else {
								return 252
							}
						} else {
							if tzpolygon.Poly[2681].Contains(lat, lng) {
								return 252
							} else {
								return 242
							}
						}
					} else if lng < 97.468121 {
						if tzpolygon.Poly[2682].Contains(lat, lng) {
							return 242
						}
						if tzpolygon.Poly[2683].Contains(lat, lng) {
							return 242
						} else {
							return 252
						}
					} else {
						if tzpolygon.Poly[2684].Contains(lat, lng) {
							return 252
						}
						if tzpolygon.Poly[2685].Contains(lat, lng) {
							return 252
						} else {
							return 242
						}
					}
				} else {
					if tzpolygon.Poly[2686].Contains(lat, lng) {
						return 252
					}
					if tzpolygon.Poly[2687].Contains(lat, lng) {
						return 252
					}
					if tzpolygon.Poly[2688].Contains(lat, lng) {
						return 252
					} else {
						return 242
					}
				}
			} else {
				if tzpolygon.Poly[2689].Contains(lat, lng) {
					return 252
				} else {
					return 242
				}
			}
		} else {
			return 252
		}
	} else if lat < 63.521722 {
		if lng < 108.759788 {
			if lat < 57.835661 {
				return 242
			} else if lng < 105.533598 {
				if lat < 60.678692 {
					if lng < 103.920502 {
						if tzpolygon.Poly[2690].Contains(lat, lng) {
							return 242
						} else {
							return 252
						}
					} else if lat < 59.257177 {
						if tzpolygon.Poly[2691].Contains(lat, lng) {
							return 252
						} else {
							return 242
						}
					} else {
						if tzpolygon.Poly[2692].Contains(lat, lng) {
							return 252
						} else {
							return 242
						}
					}
				} else {
					if tzpolygon.Poly[2693].Contains(lat, lng) {
						return 242
					} else {
						return 252
					}
				}
			} else {
				if tzpolygon.Poly[2694].Contains(lat, lng) {
					return 252
				} else {
					return 242
				}
			}
		} else if lat < 57.835661 {
			if lng < 111.985979 {
				if tzpolygon.Poly[2695].Contains(lat, lng) {
					return 228
				} else {
					return 242
				}
			} else if lat < 54.992631 {
				if lng < 113.599075 {
					if tzpolygon.Poly[2696].Contains(lat, lng) {
						return 242
					} else {
						return 228
					}
				} else if lat < 53.571115 {
					if tzpolygon.Poly[2697].Contains(lat, lng) {
						return 242
					} else {
						return 228
					}
				} else {
					if tzpolygon.Poly[2698].Contains(lat, lng) {
						return 228
					} else {
						return 242
					}
				}
			} else {
				return 242
			}
		} else if lng < 111.985979 {
			if lat < 60.678692 {
				if lng < 110.372884 {
					if tzpolygon.Poly[2699].Contains(lat, lng) {
						return 291
					} else {
						return 242
					}
				} else {
					if tzpolygon.Poly[2700].Contains(lat, lng) {
						return 291
					} else {
						return 242
					}
				}
			} else if lng < 110.372884 {
				if lat < 62.100207 {
					if tzpolygon.Poly[2701].Contains(lat, lng) {
						return 291
					}
					if tzpolygon.Poly[2702].Contains(lat, lng) {
						return 291
					} else {
						return 242
					}
				} else {
					if tzpolygon.Poly[2703].Contains(lat, lng) {
						return 291
					} else {
						return 242
					}
				}
			} else {
				if tzpolygon.Poly[2704].Contains(lat, lng) {
					return 242
				} else {
					return 291
				}
			}
		} else if lat < 60.678692 {
			if lng < 113.599075 {
				if tzpolygon.Poly[2705].Contains(lat, lng) {
					return 291
				} else {
					return 242
				}
			} else {
				if tzpolygon.Poly[2706].Contains(lat, lng) {
					return 291
				}
				if tzpolygon.Poly[2707].Contains(lat, lng) {
					return 291
				} else {
					return 242
				}
			}
		} else {
			return 291
		}
	} else if lng < 108.759788 {
		if lat < 69.207784 {
			if lng < 105.533598 {
				if tzpolygon.Poly[2708].Contains(lat, lng) {
					return 291
				} else {
					return 252
				}
			} else if lat < 66.364753 {
				if lng < 107.146693 {
					if lat < 64.943238 {
						if tzpolygon.Poly[2709].Contains(lat, lng) {
							return 242
						}
						if tzpolygon.Poly[2710].Contains(lat, lng) {
							return 291
						} else {
							return 252
						}
					} else {
						if tzpolygon.Poly[2711].Contains(lat, lng) {
							return 291
						} else {
							return 252
						}
					}
				} else if lat < 64.943238 {
					if lng < 107.953241 {
						if tzpolygon.Poly[2712].Contains(lat, lng) {
							return 242
						}
						if tzpolygon.Poly[2713].Contains(lat, lng) {
							return 291
						} else {
							return 252
						}
					} else {
						if tzpolygon.Poly[2714].Contains(lat, lng) {
							return 252
						}
						if tzpolygon.Poly[2715].Contains(lat, lng) {
							return 291
						}
						if tzpolygon.Poly[2716].Contains(lat, lng) {
							return 291
						}
						if tzpolygon.Poly[2717].Contains(lat, lng) {
							return 291
						} else {
							return 242
						}
					}
				} else {
					return 291
				}
			} else {
				if tzpolygon.Poly[2718].Contains(lat, lng) {
					return 291
				} else {
					return 252
				}
			}
		} else {
			if tzpolygon.Poly[2719].Contains(lat, lng) {
				return 291
			} else {
				return 252
			}
		}
	} else if lat < 69.207784 {
		if tzpolygon.Poly[2720].Contains(lat, lng) {
			return 242
		}
		if tzpolygon.Poly[2721].Contains(lat, lng) {
			return 242
		}
		if tzpolygon.Poly[2722].Contains(lat, lng) {
			return 242
		} else {
			return 291
		}
	} else if lng < 111.985979 {
		if lat < 72.050814 {
			if tzpolygon.Poly[2723].Contains(lat, lng) {
				return 291
			} else {
				return 252
			}
		} else if lng < 110.372884 {
			if tzpolygon.Poly[2724].Contains(lat, lng) {
				return 291
			}
			if tzpolygon.Poly[2725].Contains(lat, lng) {
				return 291
			} else {
				return 252
			}
		} else if lat < 73.472330 {
			if tzpolygon.Poly[2726].Contains(lat, lng) {
				return 291
			} else {
				return 252
			}
		} else {
			if tzpolygon.Poly[2727].Contains(lat, lng) {
				return 291
			} else {
				return 252
			}
		}
	} else {
		if tzpolygon.Poly[2728].Contains(lat, lng) {
			return 252
		}
		if tzpolygon.Poly[2729].Contains(lat, lng) {
			return 252
		} else {
			return 291
		}
	}
}
