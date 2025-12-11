package tzfind

import "gotimezone/timezonemap/tzpolygon"

func GetTzInt(lat, lng float64) int {
	if lng < 40.227580 {
		if lng < -74.790449 {
			if lat < 11.948729 {
				if lng < -148.915052 {
					if lat < -15.365572 {
						if lng < -162.907168 {
							if lat < -22.132469 {
								if lat < -31.152578 {
									if lat < -75.000000 {
										return 205
									} else if lat < -37.433796 {
										return 390
									} else {
										return 392
									}
								} else if lat < -29.030330 {
									return 390
								} else {
									return 424
								}
							} else if lat < -18.370291 {
								if lat < -19.391686 {
									if lng < -178.018393 {
										return 398
									} else {
										return 424
									}
								} else if lng < -174.409124 {
									if lng < -176.450182 {
										return 398
									} else {
										return 424
									}
								} else if lng < -171.934489 {
									return 412
								} else {
									return 424
								}
							} else if lng < -175.393670 {
								if lng < -176.944457 {
									return 398
								} else {
									return 424
								}
							} else if lng < -173.529546 {
								return 424
							} else {
								return 420
							}
						} else if lat < -18.624323 {
							if lat < -21.595903 {
								if lat < -23.126466 {
									if lat < -49.301828 {
										return 205
									} else {
										return 422
									}
								} else if lng < -157.667741 {
									return 420
								} else {
									return 422
								}
							} else {
								return 420
							}
						} else {
							return 422
						}
					} else if lng < -170.339391 {
						if lat < -8.332863 {
							if lat < -12.982796 {
								if lng < -175.919039 {
									return 426
								} else if lng < -171.122917 {
									return 389
								} else {
									return 415
								}
							} else if lng < -172.263966 {
								if lat < -9.006964 {
									return 397
								} else {
									return 399
								}
							} else if lat < -10.844975 {
								return 415
							} else {
								return 397
							}
						} else {
							return 396
						}
					} else if lat < -8.716879 {
						if lng < -162.837703 {
							if lng < -169.212472 {
								return 415
							} else {
								return 420
							}
						} else if lng < -157.674746 {
							return 420
						} else if lng < -149.992536 {
							return 405
						} else {
							return 422
						}
					} else {
						return 405
					}
				} else if lat < -19.605166 {
					if lat < -24.280320 {
						if lat < -33.406000 {
							if lat < -48.582229 {
								if lat < -66.000000 {
									if tzpolygon.Poly[0].Contains(lat, lng) {
										return 207
									} else {
										return 205
									}
								} else if lng < -74.972849 {
									if tzpolygon.Poly[1].Contains(lat, lng) {
										return 177
									} else {
										return 169
									}
								} else {
									if tzpolygon.Poly[2].Contains(lat, lng) {
										return 177
									} else {
										return 169
									}
								}
							} else {
								return 177
							}
						} else if lat < -26.087000 {
							if lng < -143.258327 {
								return 422
							} else if lat < -26.702500 {
								return 177
							} else {
								return 394
							}
						} else {
							return 417
						}
					} else if lng < -138.293890 {
						return 422
					} else if lng < -134.244799 {
						return 401
					} else {
						return 417
					}
				} else if lng < -140.967399 {
					return 422
				} else if lng < -138.120374 {
					if lat < -14.596066 {
						return 422
					} else {
						return 409
					}
				} else if lng < -86.850836 {
					if lng < -136.083016 {
						return 422
					} else if lat < 3.608283 {
						return 90
					} else {
						return 400
					}
				} else if lat < 4.215425 {
					if lat < 1.469581 {
						if lat < -8.981652 {
							return 133
						} else if lat < -3.756035 {
							if lng < -79.713051 {
								if tzpolygon.Poly[3].Contains(lat, lng) {
									return 112
								} else {
									return 133
								}
							} else {
								if tzpolygon.Poly[4].Contains(lat, lng) {
									return 112
								} else {
									return 133
								}
							}
						} else if lng < -79.655334 {
							if tzpolygon.Poly[5].Contains(lat, lng) {
								return 133
							} else {
								return 112
							}
						} else if lat < -1.143227 {
							if tzpolygon.Poly[6].Contains(lat, lng) {
								return 133
							} else {
								return 112
							}
						} else if lng < -77.222892 {
							if tzpolygon.Poly[7].Contains(lat, lng) {
								return 80
							} else {
								return 112
							}
						} else if lat < 0.163177 {
							if lng < -76.006670 {
								return 112
							} else if lat < -0.490025 {
								if tzpolygon.Poly[8].Contains(lat, lng) {
									return 133
								} else {
									return 112
								}
							} else {
								if tzpolygon.Poly[9].Contains(lat, lng) {
									return 80
								}
								if tzpolygon.Poly[10].Contains(lat, lng) {
									return 133
								} else {
									return 112
								}
							}
						} else {
							if tzpolygon.Poly[11].Contains(lat, lng) {
								return 112
							} else {
								return 80
							}
						}
					} else {
						return 80
					}
				} else if lng < -83.545675 {
					if tzpolygon.Poly[12].Contains(lat, lng) {
						return 137
					} else {
						return 90
					}
				} else if lng < -82.506021 {
					if tzpolygon.Poly[13].Contains(lat, lng) {
						return 161
					} else {
						return 90
					}
				} else if lng < -78.648235 {
					return 161
				} else if lat < 7.779632 {
					if tzpolygon.Poly[14].Contains(lat, lng) {
						return 161
					} else {
						return 80
					}
				} else {
					if tzpolygon.Poly[15].Contains(lat, lng) {
						return 161
					} else {
						return 80
					}
				}
			} else {
				return call5(lat, lng)
			}
		} else if lat < 27.433543 {
			if lng < -34.628225 {
				return call18(lat, lng)
			} else {
				return call19(lat, lng)
			}
		} else if lng < 4.940364 {
			return call25(lat, lng)
		} else {
			return call26(lat, lng)
		}
	} else if lat < 6.459000 {
		if lat < -13.507685 {
			return call28(lat, lng)
		} else if lng < 137.031744 {
			if lng < 79.769537 {
				if lng < 51.396615 {
					if lat < -9.003195 {
						if lng < 45.507035 {
							if lng < 40.934512 {
								if tzpolygon.Poly[16].Contains(lat, lng) {
									return 18
								} else {
									return 38
								}
							} else {
								if tzpolygon.Poly[17].Contains(lat, lng) {
									return 387
								} else {
									return 382
								}
							}
						} else if lat < -11.732889 {
							return 378
						} else {
							return 384
						}
					} else if lat < 1.448202 {
						if tzpolygon.Poly[18].Contains(lat, lng) {
							return 43
						} else {
							return 41
						}
					} else if lng < 44.770743 {
						if tzpolygon.Poly[19].Contains(lat, lng) {
							return 41
						}
						if tzpolygon.Poly[20].Contains(lat, lng) {
							return 43
						} else {
							return 3
						}
					} else {
						if tzpolygon.Poly[21].Contains(lat, lng) {
							return 3
						} else {
							return 41
						}
					}
				} else if lng < 56.153431 {
					return 384
				} else if lat < -6.892368 {
					if lng < 56.907685 {
						if lat < -8.768959 {
							return 384
						} else {
							return 386
						}
					} else {
						return 379
					}
				} else if lat < -5.037066 {
					return 379
				} else {
					return 385
				}
			} else {
				return call27(lat, lng)
			}
		} else if lng < 158.980861 {
			if lat < -9.690684 {
				if lng < 144.157024 {
					return 306
				} else {
					return 419
				}
			} else if lng < 143.966337 {
				if lat < -9.484383 {
					return 306
				} else if lng < 142.851886 {
					if lng < 141.647501 {
						if lat < -9.445798 {
							return 306
						} else {
							if tzpolygon.Poly[22].Contains(lat, lng) {
								return 419
							} else {
								return 244
							}
						}
					} else if lng < 142.345755 {
						if tzpolygon.Poly[23].Contains(lat, lng) {
							return 306
						} else {
							return 419
						}
					} else {
						if tzpolygon.Poly[24].Contains(lat, lng) {
							return 306
						} else {
							return 419
						}
					}
				} else if lng < 143.653847 {
					if lng < 143.338933 {
						if tzpolygon.Poly[25].Contains(lat, lng) {
							return 306
						} else {
							return 419
						}
					} else if lat < -9.389158 {
						return 306
					} else {
						return 419
					}
				} else if lat < -9.088012 {
					return 306
				} else {
					return 419
				}
			} else if lat < -0.557358 {
				if lng < 144.296103 {
					if lat < -9.305249 {
						return 306
					} else {
						return 419
					}
				} else if lng < 154.622311 {
					if tzpolygon.Poly[26].Contains(lat, lng) {
						return 391
					} else {
						return 419
					}
				} else if lat < -6.377546 {
					if tzpolygon.Poly[27].Contains(lat, lng) {
						return 391
					} else {
						return 402
					}
				} else {
					return 391
				}
			} else if lng < 154.023397 {
				return 393
			} else {
				return 418
			}
		} else if lat < -4.810850 {
			if lng < 169.050657 {
				if lat < -12.871378 {
					if lng < 163.592134 {
						return 395
					} else {
						return 402
					}
				} else {
					return 402
				}
			} else if lat < -11.406307 {
				if lng < 170.396467 {
					return 402
				} else {
					return 398
				}
			} else {
				return 399
			}
		} else if lng < 172.373701 {
			if lng < 168.336144 {
				if lng < 160.917151 {
					if lat < 0.877112 {
						return 391
					} else {
						return 418
					}
				} else if lng < 163.236405 {
					return 406
				} else if lat < 2.544000 {
					return 408
				} else {
					return 411
				}
			} else if lat < -0.645000 {
				return 423
			} else {
				return 408
			}
		} else {
			return 423
		}
	} else if lng < 115.212170 {
		if lat < 28.246987 {
			return call43(lat, lng)
		} else if lng < 69.957225 {
			if lat < 43.586429 {
				if lng < 51.009030 {
					return call32(lat, lng)
				} else {
					return call33(lat, lng)
				}
			} else if lat < 54.891446 {
				return call36(lat, lng)
			} else if lat < 55.442170 {
				if lng < 53.915395 {
					if tzpolygon.Poly[28].Contains(lat, lng) {
						return 293
					} else {
						return 350
					}
				} else if lng < 59.172064 {
					if tzpolygon.Poly[29].Contains(lat, lng) {
						return 350
					} else {
						return 293
					}
				} else {
					if tzpolygon.Poly[30].Contains(lat, lng) {
						return 293
					} else {
						return 213
					}
				}
			} else if lat < 73.603159 {
				return call35(lat, lng)
			} else {
				return 350
			}
		} else {
			return call42(lat, lng)
		}
	} else {
		return call46(lat, lng)
	}
}
