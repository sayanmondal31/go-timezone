package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call8(lat, lng float64) int {
	if lng < -64.150670 {
		if lat < -25.168567 {
			if lng < -66.537674 {
				if lng < -69.003680 {
					if tzpolygon.Poly[560].Contains(lat, lng) {
						return 60
					}
					if tzpolygon.Poly[561].Contains(lat, lng) {
						return 63
					} else {
						return 177
					}
				} else if lat < -26.780915 {
					if lng < -67.770677 {
						if lat < -27.587090 {
							if tzpolygon.Poly[562].Contains(lat, lng) {
								return 63
							} else {
								return 60
							}
						} else {
							if tzpolygon.Poly[563].Contains(lat, lng) {
								return 177
							} else {
								return 60
							}
						}
					} else {
						if tzpolygon.Poly[564].Contains(lat, lng) {
							return 63
						} else {
							return 60
						}
					}
				} else {
					if tzpolygon.Poly[565].Contains(lat, lng) {
						return 66
					}
					if tzpolygon.Poly[566].Contains(lat, lng) {
						return 66
					}
					if tzpolygon.Poly[567].Contains(lat, lng) {
						return 177
					} else {
						return 60
					}
				}
			} else if lat < -25.700714 {
				if lng < -64.268303 {
					if lat < -27.046989 {
						if tzpolygon.Poly[568].Contains(lat, lng) {
							return 60
						}
						if tzpolygon.Poly[569].Contains(lat, lng) {
							return 61
						} else {
							return 69
						}
					} else if lng < -65.402989 {
						if tzpolygon.Poly[570].Contains(lat, lng) {
							return 60
						}
						if tzpolygon.Poly[571].Contains(lat, lng) {
							return 66
						} else {
							return 69
						}
					} else {
						if tzpolygon.Poly[572].Contains(lat, lng) {
							return 61
						}
						if tzpolygon.Poly[573].Contains(lat, lng) {
							return 66
						} else {
							return 69
						}
					}
				} else {
					if tzpolygon.Poly[574].Contains(lat, lng) {
						return 66
					} else {
						return 61
					}
				}
			} else {
				if tzpolygon.Poly[575].Contains(lat, lng) {
					return 60
				} else {
					return 66
				}
			}
		} else if lat < -19.430473 {
			if lng < -69.470560 {
				if tzpolygon.Poly[576].Contains(lat, lng) {
					return 133
				} else {
					return 177
				}
			} else if lat < -22.299520 {
				if lng < -66.810615 {
					if lat < -23.734043 {
						if tzpolygon.Poly[577].Contains(lat, lng) {
							return 62
						}
						if tzpolygon.Poly[578].Contains(lat, lng) {
							return 177
						} else {
							return 66
						}
					} else {
						if tzpolygon.Poly[579].Contains(lat, lng) {
							return 62
						}
						if tzpolygon.Poly[580].Contains(lat, lng) {
							return 66
						}
						if tzpolygon.Poly[581].Contains(lat, lng) {
							return 177
						} else {
							return 132
						}
					}
				} else if lat < -23.734043 {
					if lng < -65.480642 {
						if tzpolygon.Poly[582].Contains(lat, lng) {
							return 66
						} else {
							return 62
						}
					} else {
						if tzpolygon.Poly[583].Contains(lat, lng) {
							return 66
						} else {
							return 62
						}
					}
				} else if lng < -65.480642 {
					if tzpolygon.Poly[584].Contains(lat, lng) {
						return 66
					}
					if tzpolygon.Poly[585].Contains(lat, lng) {
						return 132
					} else {
						return 62
					}
				} else if lat < -23.016782 {
					if tzpolygon.Poly[586].Contains(lat, lng) {
						return 66
					} else {
						return 62
					}
				} else {
					if tzpolygon.Poly[587].Contains(lat, lng) {
						return 62
					}
					if tzpolygon.Poly[588].Contains(lat, lng) {
						return 132
					} else {
						return 66
					}
				}
			} else if lng < -66.810615 {
				if tzpolygon.Poly[589].Contains(lat, lng) {
					return 177
				} else {
					return 132
				}
			} else {
				if tzpolygon.Poly[590].Contains(lat, lng) {
					return 62
				}
				if tzpolygon.Poly[591].Contains(lat, lng) {
					return 66
				} else {
					return 132
				}
			}
		} else if lng < -69.470560 {
			if tzpolygon.Poly[592].Contains(lat, lng) {
				return 132
			}
			if tzpolygon.Poly[593].Contains(lat, lng) {
				return 177
			} else {
				return 133
			}
		} else if lat < -16.561425 {
			if tzpolygon.Poly[594].Contains(lat, lng) {
				return 133
			}
			if tzpolygon.Poly[595].Contains(lat, lng) {
				return 133
			}
			if tzpolygon.Poly[596].Contains(lat, lng) {
				return 177
			} else {
				return 132
			}
		} else if lng < -66.810615 {
			if lat < -15.126902 {
				if tzpolygon.Poly[597].Contains(lat, lng) {
					return 133
				} else {
					return 132
				}
			} else {
				if tzpolygon.Poly[598].Contains(lat, lng) {
					return 133
				} else {
					return 132
				}
			}
		} else {
			return 132
		}
	} else if lat < -26.358070 {
		if tzpolygon.Poly[599].Contains(lat, lng) {
			return 71
		} else {
			return 61
		}
	} else if lat < -19.287647 {
		if lng < -59.068928 {
			if lat < -22.822858 {
				if lng < -61.609799 {
					if tzpolygon.Poly[600].Contains(lat, lng) {
						return 66
					}
					if tzpolygon.Poly[601].Contains(lat, lng) {
						return 71
					} else {
						return 61
					}
				} else {
					if tzpolygon.Poly[602].Contains(lat, lng) {
						return 71
					} else {
						return 61
					}
				}
			} else if lng < -61.609799 {
				if lat < -21.055253 {
					if lng < -62.880235 {
						if tzpolygon.Poly[603].Contains(lat, lng) {
							return 132
						} else {
							return 66
						}
					} else if lat < -21.939056 {
						if lng < -62.245017 {
							if tzpolygon.Poly[604].Contains(lat, lng) {
								return 61
							}
							if tzpolygon.Poly[605].Contains(lat, lng) {
								return 71
							}
							if tzpolygon.Poly[606].Contains(lat, lng) {
								return 71
							}
							if tzpolygon.Poly[607].Contains(lat, lng) {
								return 132
							} else {
								return 66
							}
						} else {
							if tzpolygon.Poly[608].Contains(lat, lng) {
								return 61
							}
							if tzpolygon.Poly[609].Contains(lat, lng) {
								return 61
							}
							if tzpolygon.Poly[610].Contains(lat, lng) {
								return 61
							} else {
								return 71
							}
						}
					} else {
						if tzpolygon.Poly[611].Contains(lat, lng) {
							return 132
						} else {
							return 71
						}
					}
				} else {
					if tzpolygon.Poly[612].Contains(lat, lng) {
						return 71
					} else {
						return 132
					}
				}
			} else {
				if tzpolygon.Poly[613].Contains(lat, lng) {
					return 132
				} else {
					return 71
				}
			}
		} else if lat < -24.634697 {
			if tzpolygon.Poly[614].Contains(lat, lng) {
				return 71
			} else {
				return 61
			}
		} else if lat < -19.834362 {
			if tzpolygon.Poly[615].Contains(lat, lng) {
				return 132
			} else {
				return 71
			}
		} else {
			if tzpolygon.Poly[616].Contains(lat, lng) {
				return 132
			} else {
				return 71
			}
		}
	} else if lng < -61.161085 {
		return 132
	} else if lat < -16.490012 {
		if tzpolygon.Poly[617].Contains(lat, lng) {
			return 92
		} else {
			return 132
		}
	} else {
		if tzpolygon.Poly[618].Contains(lat, lng) {
			return 92
		} else {
			return 132
		}
	}
}
