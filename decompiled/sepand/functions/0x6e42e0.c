// rea decompile_all
// name: main.readPacketHello
// address: 0x6e42e0
// body: available
// range: 0x6e42e0-0x6e452c inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_readPacketHello(io_Reader input,int count,int ~r0,error ~r1)

{
  error err;
  error err_00;
  int *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  int *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  int in_RCX;
  int extraout_RBX;
  int extraout_RBX_00;
  void *in_RDI;
  void *~r0_00;
  void *~r0_01;
  void *extraout_RDI;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  io_Reader in_stack_ffffffffffffffb8;
  __uint8 in_stack_ffffffffffffffc8;
  internal_abi_ITab *in_stack_ffffffffffffffe0;
  void *in_stack_ffffffffffffffe8;
  int *piVar1;
  
                    /* Unresolved local var: uint8[11] * &hello@[???]
                       Unresolved local var: uint8 lane@[???]
                       Unresolved local var: uint8 carrier@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI;
  }
  if (in_RCX == 1) {
                    /* Unresolved local var: uint8[9] * &hello@[???] */
    runtime_newobject((internal_abi_Type *)&DAT_00a60360,(void *)~r0);
    err_00.data = in_stack_ffffffffffffffe8;
    err_00.tab = in_stack_ffffffffffffffe0;
    io_ReadAtLeast(in_stack_ffffffffffffffb8,in_stack_ffffffffffffffc8,count,~r0,err_00);
                    /* Unresolved local var: error err@[???] */
    if (extraout_RBX_00 != 0) {
      return;
    }
    if ((*extraout_RAX_03 == 0xa3450494e555404) && (*(byte *)(extraout_RAX_03 + 1) < 2)) {
      return;
    }
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
    extraout_RAX_04[1] = 0x10;
    *extraout_RAX_04 =
         "invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed pr..." /* TRUNCATED STRING LITERAL */
    ;
    return;
  }
  if (in_RCX != 2) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_02[1] = 0x15;
    *extraout_RAX_02 =
         "invalid carrier countinvalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkrouteattrfeature not supportedtoo many Host headersmalformed Host header%03d status code %d\r\nPrecondition RequiredInternal Server Errorblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expiredIPv4 address too longunexpected slice sizekey is not comparablenegative shift amountdataindependenttimingsystem goroutine wait/gc/heap/allocs:bytesruntime: work.nwait=  previous allocCount=, levelBits[level] = runtime: searchIdx = profiler hash bucketsruntime: mappedReady=runtime: totalMapped=defer on system stackpanic on system stackasync stack too large_cgo_unsetenv missingstartm: m is spinningstartlockedm: m has pfindRunnable: wrong ppreempt at unknown pcreleasep: invalid argcheckdead: runnable g from outside bubble\nruntime: newstack at runtime: newstack sp=runtime: confused by timer data corruptionbufio: negative countdecompression failureunsupported extensiontls: KeyLogWriter: %wMLDSA44MLDSA65MLDSA87cipher_suites aead_id of unexported methodunexpected value stepreflect.Value.SetZeroreflect.Value.Pointerreflect.Value.SetUintreflectlite.Value.Lenbad type in compare: 186264514923095703125931322574615478515625NO_RFC7540_PRIORITIESUNKNOWN_FRAME_TYPE_%dframe_ping_has_streamover_max_streams_racetoo_many_early_resetsconcurrent map writes/proc/self/mountinfo"
    ;
    return;
  }
  runtime_newobject((internal_abi_Type *)&DAT_00a5cfe8,(void *)~r0);
  err.data = extraout_RAX;
  err.tab = in_stack_ffffffffffffffe0;
  piVar1 = extraout_RAX;
  io_ReadAtLeast(in_stack_ffffffffffffffb8,in_stack_ffffffffffffffc8,count,~r0,err);
                    /* Unresolved local var: error err@[???] */
  if (extraout_RBX != 0) {
    return;
  }
  if ((*piVar1 != 0xa3450494e555405) || ((char)piVar1[1] != '\x02')) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
    extraout_RAX_00[1] = 0x10;
    *extraout_RAX_00 =
         "invalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format..." /* TRUNCATED STRING LITERAL */
    ;
    return;
  }
  if ((*(char *)((int)piVar1 + 9) == '\x01') && (*(byte *)((int)piVar1 + 10) == 0)) {
    return;
  }
  if ((*(char *)((int)piVar1 + 9) == '\0') && (*(byte *)((int)piVar1 + 10) < 2)) {
    return;
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
  extraout_RAX_01[1] = 0x15;
  *extraout_RAX_01 =
       "invalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkrouteattrfeature not supportedtoo many Host headersmalformed Host header%03d status code %d\r\nPrecondition RequiredInternal Server Errorblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expiredIPv4 address too longunexpected slice sizekey is not comparablenegative shift amountdataindependenttimingsystem goroutine wait/gc/heap/allocs:bytesruntime: work.nwait=  previous allocCount=, levelBits[level] = runtime: searchIdx = profiler hash bucketsruntime: mappedReady=runtime: totalMapped=defer on system stackpanic on system stackasync stack too large_cgo_unsetenv missingstartm: m is spinningstartlockedm: m has pfindRunnable: wrong ppreempt at unknown pcreleasep: invalid argcheckdead: runnable g from outside bubble\nruntime: newstack at runtime: newstack sp=runtime: confused by timer data corruptionbufio: negative countdecompression failureunsupported extensiontls: KeyLogWriter: %wMLDSA44MLDSA65MLDSA87cipher_suites aead_id of unexported methodunexpected value stepreflect.Value.SetZeroreflect.Value.Pointerreflect.Value.SetUintreflectlite.Value.Lenbad type in compare: 186264514923095703125931322574615478515625NO_RFC7540_PRIORITIESUNKNOWN_FRAME_TYPE_%dframe_ping_has_streamover_max_streams_racetoo_many_early_resetsconcurrent map writes/proc/self/mountinfo"
  ;
  return;
}

