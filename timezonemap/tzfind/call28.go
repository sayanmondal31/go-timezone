package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call28(lat, lng float64) int {
	if lat < -25.996391 {
		if lat < -39.287226 {
			if lat < -47.545812 {
				if lat < -64.000000 {
					if lng < 86.000000 {
						if lat < -86.000000 {
							return 205
						} else if lng < 55.000000 {
							if tzpolygon.Poly[1850].Contains(lat, lng) {
								return 208
							} else {
								return 205
							}
						} else if lng < 77.500000 {
							if tzpolygon.Poly[1851].Contains(lat, lng) {
								return 204
							} else {
								return 205
							}
						} else {
							if tzpolygon.Poly[1852].Contains(lat, lng) {
								return 205
							} else {
								return 201
							}
						}
					} else {
						if tzpolygon.Poly[1853].Contains(lat, lng) {
							return 200
						}
						if tzpolygon.Poly[1854].Contains(lat, lng) {
							return 202
						}
						if tzpolygon.Poly[1855].Contains(lat, lng) {
							return 210
						}
						if tzpolygon.Poly[1856].Contains(lat, lng) {
							return 315
						} else {
							return 205
						}
					}
				} else if lng < 159.340270 {
					if lat < -52.187445 {
						return 203
					} else {
						return 383
					}
				} else {
					return 390
				}
			} else if lng < 146.810136 {
				if lng < 144.428469 {
					if lng < 52.617433 {
						return 383
					} else if lat < -40.420775 {
						return 311
					} else {
						if tzpolygon.Poly[1857].Contains(lat, lng) {
							return 311
						} else {
							return 308
						}
					}
				} else {
					return 311
				}
			} else if lng < 148.569095 {
				return 311
			} else {
				return 390
			}
		} else if lng < 134.366448 {
			if lng < 122.277320 {
				if lng < 77.849497 {
					return 383
				} else {
					return 315
				}
			} else if lng < 124.235687 {
				return 315
			} else if lat < -33.684270 {
				return 305
			} else {
				if tzpolygon.Poly[1858].Contains(lat, lng) {
					return 309
				}
				if tzpolygon.Poly[1859].Contains(lat, lng) {
					return 310
				}
				if tzpolygon.Poly[1860].Contains(lat, lng) {
					return 315
				} else {
					return 305
				}
			}
		} else if lng < 137.999053 {
			if lat < -33.624782 {
				return 305
			} else {
				if tzpolygon.Poly[1861].Contains(lat, lng) {
					return 309
				} else {
					return 305
				}
			}
		} else if lng < 153.695857 {
			if lat < -38.854388 {
				if lat < -39.198478 {
					if lng < 146.594326 {
						if tzpolygon.Poly[1862].Contains(lat, lng) {
							return 314
						} else {
							return 311
						}
					} else {
						return 311
					}
				} else {
					return 314
				}
			} else if lng < 145.847455 {
				if lat < -32.425390 {
					if lng < 141.923254 {
						if lat < -35.454133 {
							if tzpolygon.Poly[1863].Contains(lat, lng) {
								return 314
							} else {
								return 305
							}
						} else {
							if tzpolygon.Poly[1864].Contains(lat, lng) {
								return 305
							}
							if tzpolygon.Poly[1865].Contains(lat, lng) {
								return 316
							} else {
								return 314
							}
						}
					} else if lat < -35.639889 {
						if tzpolygon.Poly[1866].Contains(lat, lng) {
							return 316
						} else {
							return 314
						}
					} else if lng < 143.885355 {
						if lat < -34.032639 {
							if lng < 142.904304 {
								if lat < -34.836264 {
									return 314
								} else if lng < 142.413779 {
									if tzpolygon.Poly[1867].Contains(lat, lng) {
										return 314
									} else {
										return 316
									}
								} else {
									if tzpolygon.Poly[1868].Contains(lat, lng) {
										return 316
									} else {
										return 314
									}
								}
							} else {
								if tzpolygon.Poly[1869].Contains(lat, lng) {
									return 316
								} else {
									return 314
								}
							}
						} else {
							return 316
						}
					} else {
						if tzpolygon.Poly[1870].Contains(lat, lng) {
							return 314
						} else {
							return 316
						}
					}
				} else {
					if tzpolygon.Poly[1871].Contains(lat, lng) {
						return 305
					}
					if tzpolygon.Poly[1872].Contains(lat, lng) {
						return 306
					}
					if tzpolygon.Poly[1873].Contains(lat, lng) {
						return 307
					} else {
						return 316
					}
				}
			} else if lat < -32.425390 {
				if lng < 149.227650 {
					if lat < -35.639889 {
						if lng < 147.537553 {
							if tzpolygon.Poly[1874].Contains(lat, lng) {
								return 316
							} else {
								return 314
							}
						} else {
							if tzpolygon.Poly[1875].Contains(lat, lng) {
								return 316
							} else {
								return 314
							}
						}
					} else {
						return 316
					}
				} else {
					if tzpolygon.Poly[1876].Contains(lat, lng) {
						return 314
					} else {
						return 316
					}
				}
			} else if lng < 149.771656 {
				if tzpolygon.Poly[1877].Contains(lat, lng) {
					return 316
				} else {
					return 306
				}
			} else if lat < -29.210890 {
				return 316
			} else if lng < 151.733756 {
				if tzpolygon.Poly[1878].Contains(lat, lng) {
					return 316
				} else {
					return 306
				}
			} else if lat < -27.603641 {
				if lng < 152.714807 {
					if tzpolygon.Poly[1879].Contains(lat, lng) {
						return 316
					} else {
						return 306
					}
				} else {
					if tzpolygon.Poly[1880].Contains(lat, lng) {
						return 306
					} else {
						return 316
					}
				}
			} else {
				return 306
			}
		} else if lng < 168.226126 {
			if lat < -30.311389 {
				return 313
			} else {
				return 413
			}
		} else {
			return 390
		}
	} else if lng < 147.113234 {
		if lng < 123.277466 {
			if lng < 63.715132 {
				if lng < 56.050791 {
					if lng < 41.054591 {
						return 38
					} else if lng < 52.838006 {
						return 378
					} else {
						return 388
					}
				} else {
					return 386
				}
			} else {
				return 315
			}
		} else if lng < 138.027371 {
			if lng < 123.682389 {
				return 315
			} else if lng < 129.001483 {
				if tzpolygon.Poly[1881].Contains(lat, lng) {
					return 309
				} else {
					return 315
				}
			} else if lng < 135.982432 {
				return 309
			} else if lng < 137.036848 {
				return 309
			} else {
				if tzpolygon.Poly[1882].Contains(lat, lng) {
					return 306
				} else {
					return 309
				}
			}
		} else {
			return 306
		}
	} else if lng < 153.414978 {
		if lng < 149.238945 {
			if lng < 148.419809 {
				return 306
			} else {
				if tzpolygon.Poly[1883].Contains(lat, lng) {
					return 312
				} else {
					return 306
				}
			}
		} else {
			return 306
		}
	} else if lng < 166.058459 {
		return 414
	} else if lat < -22.139087 {
		return 414
	} else if lng < 170.449982 {
		if lat < -21.090611 {
			return 414
		} else {
			if tzpolygon.Poly[1884].Contains(lat, lng) {
				return 414
			} else {
				return 395
			}
		}
	} else {
		return 398
	}
}
