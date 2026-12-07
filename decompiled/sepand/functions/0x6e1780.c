// rea decompile_all
// name: main.(*NativeServer).authorized
// address: 0x6e1780
// body: available
// range: 0x6e1780-0x6e19c4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___NativeServer__authorized(main_NativeServer *n,net_http_Request *r,bool ~r0)

{
  uint8 *puVar1;
  main_Endpoint e;
  string ~r0_00;
  string a1;
  string ~r0_01;
  string ~r0_02;
  char cVar2;
  char extraout_AL;
  void *~r0_03;
  undefined8 *extraout_RAX;
  int iVar3;
  undefined1 extraout_BL;
  undefined1 extraout_BL_00;
  int extraout_RBX;
  int extraout_RBX_00;
  uintptr *puVar4;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  main_NativeServer *pmStack0000000000000008;
  net_http_Request *pnStack0000000000000010;
  string in_stack_ffffffffffffff80;
  uint8 *in_stack_ffffffffffffff90;
  uint8 *in_stack_ffffffffffffff98;
  int in_stack_ffffffffffffffa0;
  undefined6 in_stack_ffffffffffffffa8;
  undefined1 uVar5;
  undefined1 uVar6;
  uint8 local_50 [32];
  int ~r0_len;
  int x_len;
  string *~r0_ptr;
  uint8 *x_ptr;
  net_http_Header local_10;
  
  pmStack0000000000000008 = n;
  pnStack0000000000000010 = r;
                    /* Unresolved local var: bool lengthPresent@[???]
                       Unresolved local var: bool protocolPresent@[???]
                       Unresolved local var: []string auth@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  if (pnStack0000000000000010->Header == (net_http_Header)0x0) {
    ~r0_ptr = (string *)0x0;
    ~r0_len = 0;
  }
  else {
    ~r0_00.len = (int)in_stack_ffffffffffffff98;
    ~r0_00.str = in_stack_ffffffffffffff90;
    local_10 = pnStack0000000000000010->Header;
    net_textproto_CanonicalMIMEHeaderKey(in_stack_ffffffffffffff80,~r0_00);
    runtime_mapaccess1_faststr
              ((internal_abi_MapType *)&DAT_00abc7d0,(internal_runtime_maps_Map *)local_10,
               in_stack_ffffffffffffff80,~r0_03);
    ~r0_ptr = (string *)*extraout_RAX;
    ~r0_len = extraout_RAX[1];
  }
  runtime_mapaccess2_faststr
            ((internal_abi_MapType *)&DAT_00ac4cc0,
             (internal_runtime_maps_Map *)pnStack0000000000000010->Header,in_stack_ffffffffffffff80,
             "Content-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtraceallocfreeGC assist waitfinalizer waitsync.Cond.WaitSIGABRT: aborts.allocCount= Value of type runtime: mmap(nil elem type! to finalizer  finalizers + GC worker initruntime: full=runtime: want=scan: class L MB; allocated allspans arrayscavenge indexno deferreturnbad restart PC, called from\n-thread limit\nstopm spinningruntime: p id  nmidlelocked= needspinning= schedticks=[ randinit twicestore64 failedsemaRoot queuebad allocCountbad span statestack overflow untyped args  out of range no module data in goroutine runtime: goid=bad record MACinvalid syntaxunsafe.Pointer on zero Valueunknown method1907348632812595367431640625RCodeNameErrorResourceHeaderunreachable:  Accept-CharsetDkim-SignaturePROTOCOL_ERRORINTERNAL_ERRORREFUSED_STREAMMAX_FRAME_SIZEfirst_settingsping_on_streamtrailers_boguscontent-lengthREQUEST_METHODmalformed filesyscall failedcrypto/fips140mime/multipartx509sha256skidasynctimerchanzero parameter/etc/ssl/certsMLKEM1024-P384surrogate pairunknown optionneed more dataaccept-charsetdata truncatedunknown dsbytelistener failedcollector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan m..." /* TRUNCATED STRING LITERAL */
             ,true);
  uVar6 = extraout_BL;
  runtime_mapaccess2_faststr
            ((internal_abi_MapType *)&DAT_00ac4cc0,
             (internal_runtime_maps_Map *)pnStack0000000000000010->Header,in_stack_ffffffffffffff80,
             ":protocolnative_gointerfacerate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
             ,true);
  uVar5 = extraout_BL_00;
  if (pnStack0000000000000010->ProtoMajor == 2) {
    if ((pnStack0000000000000010->Method).len == 7) {
      puVar1 = (pnStack0000000000000010->Method).str;
      if (*(sdword *)puVar1 == 0x4e4e4f43) {
        if (*(short *)(puVar1 + 4) == 0x4345) {
          if (puVar1[6] == 0x54) {
            e.Port = (int)in_stack_ffffffffffffff90;
            e.Host = in_stack_ffffffffffffff80;
            ~r0_01.len = in_stack_ffffffffffffffa0;
            ~r0_01.str = in_stack_ffffffffffffff98;
            main_Endpoint_String(e,~r0_01);
            if (extraout_RBX == (pnStack0000000000000010->Host).len) {
              runtime_memequal();
              cVar2 = extraout_AL;
            }
            else {
              cVar2 = '\0';
            }
          }
          else {
            cVar2 = '\0';
          }
        }
        else {
          cVar2 = '\0';
        }
      }
      else {
        cVar2 = '\0';
      }
    }
    else {
      cVar2 = '\0';
    }
  }
  else {
    cVar2 = '\0';
  }
  if ((cVar2 != '\0') && (~r0_len == 1)) {
    puVar4 = (uintptr *)~r0_ptr->str;
    x_len = ~r0_ptr->len;
    if (puVar4 == (uintptr *)0x0) {
      puVar4 = &runtime_zerobase;
    }
    a1.len = (int)in_stack_ffffffffffffff98;
    a1.str = in_stack_ffffffffffffff90;
    ~r0_02.len._0_6_ = in_stack_ffffffffffffffa8;
    ~r0_02.str = (uint8 *)in_stack_ffffffffffffffa0;
    ~r0_02.len._6_1_ = uVar5;
    ~r0_02.len._7_1_ = uVar6;
    x_ptr = (uint8 *)puVar4;
    runtime_concatstring2(&local_50,in_stack_ffffffffffffff80,a1,~r0_02);
                    /* Unresolved local var: uint8 v@[???]
                       Unresolved local var: int i@[???] */
    if (extraout_RBX_00 == x_len) {
      for (iVar3 = 0; iVar3 < x_len; iVar3 = iVar3 + 1) {
      }
    }
  }
  return;
}

