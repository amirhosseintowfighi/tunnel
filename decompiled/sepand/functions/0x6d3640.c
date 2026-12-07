// rea decompile_all
// name: main.(*tunBatchBuffer).drain
// address: 0x6d3640
// body: available
// range: 0x6d3640-0x6d3a13 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___tunBatchBuffer__drain(main_tunBatchBuffer *b,func___uint8___int__error_ **read,bool ~r0)

{
  uint uVar1;
  uint uVar2;
  func___uint8___int__error_ *pfVar3;
  char extraout_AL;
  char extraout_AL_00;
  char extraout_AL_01;
  undefined8 extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *puVar4;
  main_tunBatchBuffer *extraout_RAX_03;
  main_tunBatchBuffer *extraout_RAX_04;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  undefined8 extraout_RCX_03;
  void *pvVar5;
  undefined8 extraout_RBX;
  func___uint8___int__error_ **extraout_RBX_00;
  undefined1 *puVar6;
  undefined1 *unaff_RBP;
  undefined1 *puVar7;
  int iVar8;
  int extraout_RSI;
  int extraout_RSI_00;
  internal_abi_ITab *extraout_RDI;
  internal_abi_ITab *~r0_00;
  main_tunBatchBuffer *extraout_R8;
  main_tunBatchBuffer *extraout_R8_00;
  main_tunBatchBuffer *extraout_R8_01;
  uint8 *extraout_R9;
  uint8 *puVar9;
  int extraout_R10;
  int iVar10;
  int *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  int unaff_R14;
  uintptr err_itab;
  uint8 *err_data;
  
  do {
    puVar6 = (undefined1 *)register0x00000020;
    puVar7 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar7 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      puVar6 = (undefined1 *)((int)register0x00000020 + -0x40);
      *(main_tunBatchBuffer **)((int)register0x00000020 + 8) = b;
      *(func___uint8___int__error_ ***)((int)register0x00000020 + 0x10) = read;
LAB_006d3666:
      pvVar5 = main_errTunReadPending.data;
      if (0x1f < b->count) {
        return;
      }
      uVar2 = b->used;
      uVar1 = b->maxPacket + uVar2;
      if ((0x10000 < (int)uVar1) || (0x3f < b->work)) {
        if (b->count != 0) {
          return;
        }
        (b->err).tab = main_errTunReadPending.tab;
        if (runtime_writeBarrier._0_4_ != 0) {
          *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d39b1;
          runtime_gcWriteBarrier2();
          *extraout_R11_03 = pvVar5;
          extraout_R11_03[1] = extraout_RCX_03;
          b = extraout_RAX_03;
        }
        (b->err).data = pvVar5;
        return;
      }
      b->work = b->work + 1;
      if (0x10000 < uVar1) goto LAB_006d39ea;
      if (uVar1 < uVar2) goto LAB_006d39e5;
      pfVar3 = *read;
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d36fb;
      (*pfVar3)(*(__uint8 *)((int)register0x00000020 + -0x40),
                (int)(b->storage + ((int)(uVar2 - 0x10000) >> 0x3f & uVar2)),
                *(error *)((int)register0x00000020 + -0x28));
      *(undefined8 *)((int)register0x00000020 + -0x18) = extraout_RBX;
      *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RCX;
      *(undefined8 *)((int)register0x00000020 + -0x20) = extraout_RAX;
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d3725;
      errors_Is(*(error *)((int)register0x00000020 + -0x40),
                *(error *)((int)register0x00000020 + -0x30),SUB81(extraout_RBX,0));
      if (extraout_AL != '\0') {
        b = *(main_tunBatchBuffer **)((int)register0x00000020 + 8);
LAB_006d365e:
                    /* Unresolved local var: int n@[???]
                       Unresolved local var: error err@[???] */
        read = *(func___uint8___int__error_ ***)((int)register0x00000020 + 0x10);
        goto LAB_006d3666;
      }
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d3750;
      errors_Is(*(error *)((int)register0x00000020 + -0x40),
                *(error *)((int)register0x00000020 + -0x30),
                SUB81(*(undefined8 *)((int)register0x00000020 + -0x18),0));
      if (extraout_AL_00 != '\0') {
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d3775;
      errors_Is(*(error *)((int)register0x00000020 + -0x40),
                *(error *)((int)register0x00000020 + -0x30),
                SUB81(*(undefined8 *)((int)register0x00000020 + -0x18),0));
      if (extraout_AL_01 != '\0') {
        return;
      }
      iVar8 = *(int *)((int)register0x00000020 + -0x20);
      if (iVar8 < 0) {
        ~r0_00 = *(internal_abi_ITab **)((int)register0x00000020 + -0x18);
        if (~r0_00 != (internal_abi_ITab *)0x0) {
          iVar8 = 0;
        }
      }
      else {
        ~r0_00 = *(internal_abi_ITab **)((int)register0x00000020 + -0x18);
      }
      if ((iVar8 < 0) ||
         (b = *(main_tunBatchBuffer **)((int)register0x00000020 + 8), b->maxPacket < iVar8)) {
        *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d3919;
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
        extraout_RAX_01[1] = 0x17;
        *extraout_RAX_01 = &DAT_0076234e;
        iVar8 = *(int *)((int)register0x00000020 + 8);
        *(undefined ***)(iVar8 + 0x10320) = &PTR_DAT_00ad1138;
        puVar4 = extraout_RAX_01;
        if (runtime_writeBarrier._0_4_ != 0) {
          *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d3953;
          runtime_gcWriteBarrier2();
          *extraout_R11_02 = extraout_RAX_02;
          extraout_R11_02[1] = extraout_RCX_02;
          puVar4 = extraout_RAX_02;
          iVar8 = extraout_RSI_00;
        }
        *(undefined8 **)(iVar8 + 0x10328) = puVar4;
        return;
      }
      if (iVar8 < 1) {
LAB_006d3869:
        pvVar5 = io_EOF.data;
        if (~r0_00 != (internal_abi_ITab *)0x0) {
          (b->err).tab = ~r0_00;
          if (runtime_writeBarrier._0_4_ == 0) {
            pvVar5 = *(void **)((int)register0x00000020 + -0x10);
          }
          else {
            *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d38e5;
            runtime_gcWriteBarrier2();
            pvVar5 = *(void **)((int)register0x00000020 + -0x10);
            *extraout_R11_01 = pvVar5;
            extraout_R11_01[1] = extraout_RCX_01;
            b = extraout_R8_01;
          }
          (b->err).data = pvVar5;
          return;
        }
        if (iVar8 == 0) {
          (b->err).tab = io_EOF.tab;
          if (runtime_writeBarrier._0_4_ != 0) {
            *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d38a5;
            runtime_gcWriteBarrier2();
            *extraout_R11_00 = pvVar5;
            extraout_R11_00[1] = extraout_RCX_00;
            b = extraout_R8_00;
          }
          (b->err).data = pvVar5;
          return;
        }
        goto LAB_006d365e;
      }
      uVar1 = b->used;
      if (iVar8 + uVar1 < 0x10001) {
        if (uVar1 <= iVar8 + uVar1) {
          uVar2 = b->count;
          puVar9 = b->storage + ((int)(uVar1 - 0x10000) >> 0x3f & uVar1);
          if (uVar2 < 0x20) {
            iVar10 = uVar2 * 3;
            b->packets[uVar2].len = iVar8;
            b->packets[uVar2].cap = -(uVar1 - 0x10000);
            if (runtime_writeBarrier._0_4_ != 0) {
              *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d384c;
              runtime_gcWriteBarrier2();
              *extraout_R11 = (int)extraout_R9;
              extraout_R11[1] = extraout_RAX_00;
              iVar8 = extraout_RSI;
              ~r0_00 = extraout_RDI;
              b = extraout_R8;
              puVar9 = extraout_R9;
              iVar10 = extraout_R10;
            }
            (&b->packets[0].array)[iVar10] = puVar9;
            b->used = b->used + iVar8;
            b->count = b->count + 1;
            goto LAB_006d3869;
          }
          *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d39d4;
          runtime_panicBounds();
        }
        *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d39d9;
        runtime_panicBounds();
      }
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d39e5;
      runtime_panicBounds();
LAB_006d39e5:
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d39ea;
      runtime_panicBounds();
LAB_006d39ea:
      *(undefined8 *)((int)register0x00000020 + -0x48) = 0x6d39f4;
      runtime_panicBounds();
      b = extraout_RAX_04;
      read = extraout_RBX_00;
    }
    *(main_tunBatchBuffer **)(puVar6 + 8) = b;
    *(func___uint8___int__error_ ***)(puVar6 + 0x10) = read;
    *(undefined8 *)(puVar6 + -8) = 0x6d3a05;
    runtime_morestack_noctxt();
    b = *(main_tunBatchBuffer **)(puVar6 + 8);
    read = *(func___uint8___int__error_ ***)(puVar6 + 0x10);
    register0x00000020 = (BADSPACEBASE *)puVar6;
    unaff_RBP = puVar7;
  } while( true );
}

